package orchestrator

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/commando-team/smart-path/internal/channel"
	"github.com/commando-team/smart-path/internal/db"
	"github.com/commando-team/smart-path/internal/domain"
	"github.com/commando-team/smart-path/internal/logger"
	"github.com/commando-team/smart-path/internal/router"
	"github.com/google/uuid"
)

const (
	StatusPending       = "pending"
	StatusRouting       = "routing"
	StatusProcessing    = "processing"
	StatusSuccess       = "success"
	StatusFailure       = "failure"
	StatusIndeterminate = "indeterminate"
)

type PaymentRepository interface {
	UpdateStatus(ctx context.Context, paymentID uuid.UUID, status string) error
}

type ChannelRepository interface {
	GetActiveChannels(ctx context.Context) ([]*domain.Channel, error)
	RecordAttempt(ctx context.Context, channelID uuid.UUID, success bool, latencyMs int64) error
}

type AttemptRepository interface {
	CreateAttempt(ctx context.Context, attempt domain.PaymentAttempt) error
}

type ChannelGateway interface {
	Process(ctx context.Context, ch *domain.Channel, payment *db.Payment) (channel.ChannelResult, error)
	CheckStatus(ctx context.Context, ch *domain.Channel, payment *db.Payment) (channel.ChannelResult, error)
}

type Orchestrator struct {
	log         *slog.Logger
	paymentRepo PaymentRepository
	channelRepo ChannelRepository
	attemptRepo AttemptRepository
	gateway     ChannelGateway
}

func New(
	log *slog.Logger,
	paymentRepo PaymentRepository,
	channelRepo ChannelRepository,
	attemptRepo AttemptRepository,
	gateway ChannelGateway,
) *Orchestrator {
	if gateway == nil {
		gateway = channel.NewSimulator()
	}

	return &Orchestrator{
		log:         log,
		paymentRepo: paymentRepo,
		channelRepo: channelRepo,
		attemptRepo: attemptRepo,
		gateway:     gateway,
	}
}

func (o *Orchestrator) ProcessPayment(ctx context.Context, payment *db.Payment) error {
	return o.ProcessPaymentWithStrategy(ctx, payment, router.StrategySmart)
}

func (o *Orchestrator) ProcessPaymentWithStrategy(
	ctx context.Context,
	payment *db.Payment,
	strategy router.RoutingStrategy,
) error {
	if strategy != router.StrategyCheap && strategy != router.StrategySmart {
		strategy = router.StrategySmart
	}

	o.log.Info("starting payment processing",
		slog.String("payment_id", payment.ID.String()),
		slog.String("strategy", string(strategy)),
	)

	channels, err := o.channelRepo.GetActiveChannels(ctx)
	if err != nil {
		o.log.Error("failed to load channels", logger.Err(err))
		return o.paymentRepo.UpdateStatus(ctx, payment.ID, StatusFailure)
	}

	triedChannels := make(map[string]bool)
	var attemptNum int32

	for {
		if err := o.paymentRepo.UpdateStatus(ctx, payment.ID, StatusRouting); err != nil {
			return fmt.Errorf("failed to update status to ROUTING: %w", err)
		}

		decision := router.SelectChannel(channels, strategy, triedChannels)
		selectedChannel := decision.Selected

		if selectedChannel == nil {
			attemptNum++
			o.log.Warn("no available channels left for payment",
				slog.String("payment_id", payment.ID.String()),
				slog.String("reason", decision.Reason),
			)
			o.saveAttempt(ctx, o.log, payment.ID, attemptNum, nil, decision, StatusFailure, decision.Reason, 0)
			return o.paymentRepo.UpdateStatus(ctx, payment.ID, StatusFailure)
		}

		attemptNum++
		triedChannels[selectedChannel.Id.String()] = true

		o.log.Info("routing decision",
			slog.String("payment_id", payment.ID.String()),
			slog.Int("attempt", int(attemptNum)),
			slog.String("channel", selectedChannel.Name),
			slog.String("reason", decision.Reason),
		)

		if err := o.paymentRepo.UpdateStatus(ctx, payment.ID, StatusProcessing); err != nil {
			return err
		}

		start := time.Now()
		result, simErr := o.gateway.Process(ctx, selectedChannel, payment)
		latency := time.Since(start)
		latencyMs := latency.Milliseconds()

		logWithParams := o.log.With(
			slog.String("payment_id", payment.ID.String()),
			slog.String("channel", selectedChannel.Name),
			slog.Int64("latency_ms", latencyMs),
		)

		switch result {
		case channel.Success:
			logWithParams.Info("payment successful")
			o.recordChannelAttempt(ctx, logWithParams, selectedChannel.Id, true, latencyMs)
			o.saveAttempt(ctx, logWithParams, payment.ID, attemptNum, selectedChannel, decision, "success", "", latencyMs)
			return o.paymentRepo.UpdateStatus(ctx, payment.ID, StatusSuccess)

		case channel.InsufficientFunds:
			logWithParams.Warn("insufficient funds, failing payment", logger.Err(simErr))
			o.recordChannelAttempt(ctx, logWithParams, selectedChannel.Id, true, latencyMs)
			o.saveAttempt(ctx, logWithParams, payment.ID, attemptNum, selectedChannel, decision, "insufficient_funds", errReason(simErr), latencyMs)
			return o.paymentRepo.UpdateStatus(ctx, payment.ID, StatusFailure)

		case channel.Timeout:
			logWithParams.Warn("channel timeout, checking status...")
			if err := o.paymentRepo.UpdateStatus(ctx, payment.ID, StatusIndeterminate); err != nil {
				return fmt.Errorf("failed to update status to INDETERMINATE: %w", err)
			}

			checkResult, _ := o.gateway.CheckStatus(ctx, selectedChannel, payment)
			if checkResult == channel.Success {
				o.recordChannelAttempt(ctx, logWithParams, selectedChannel.Id, true, latencyMs)
				o.saveAttempt(ctx, logWithParams, payment.ID, attemptNum, selectedChannel, decision, "success", "gateway timeout resolved as success", latencyMs)
				return o.paymentRepo.UpdateStatus(ctx, payment.ID, StatusSuccess)
			}

			o.recordChannelAttempt(ctx, logWithParams, selectedChannel.Id, false, latencyMs)
			o.saveAttempt(ctx, logWithParams, payment.ID, attemptNum, selectedChannel, decision, "timeout", errReason(simErr), latencyMs)

		case channel.TechnicalError:
			logWithParams.Warn("technical failure, retrying with next channel", logger.Err(simErr))
			o.recordChannelAttempt(ctx, logWithParams, selectedChannel.Id, false, latencyMs)
			o.saveAttempt(ctx, logWithParams, payment.ID, attemptNum, selectedChannel, decision, "technical_error", errReason(simErr), latencyMs)

		case channel.Failure:
			logWithParams.Warn("channel failure, retrying with next channel")
			o.recordChannelAttempt(ctx, logWithParams, selectedChannel.Id, false, latencyMs)
			o.saveAttempt(ctx, logWithParams, payment.ID, attemptNum, selectedChannel, decision, "failure", errReason(simErr), latencyMs)
		}
	}
}

func (o *Orchestrator) recordChannelAttempt(
	ctx context.Context,
	log *slog.Logger,
	channelID uuid.UUID,
	success bool,
	latencyMs int64,
) {
	if err := o.channelRepo.RecordAttempt(ctx, channelID, success, latencyMs); err != nil {
		log.Warn("failed to record channel metrics", logger.Err(err))
	}
}

func (o *Orchestrator) saveAttempt(
	ctx context.Context,
	log *slog.Logger,
	paymentID uuid.UUID,
	attemptNum int32,
	ch *domain.Channel,
	decision router.RoutingDecision,
	status string,
	reason string,
	latencyMs int64,
) {
	if o.attemptRepo == nil {
		return
	}

	var channelID *uuid.UUID
	var channelName string
	if ch != nil {
		id := ch.Id
		channelID = &id
		channelName = ch.Name
	}

	err := o.attemptRepo.CreateAttempt(ctx, domain.PaymentAttempt{
		PaymentID:          paymentID,
		AttemptNumber:      attemptNum,
		ChannelID:          channelID,
		ChannelName:        channelName,
		Strategy:           string(decision.Strategy),
		SelectionReason:    decision.Reason,
		CandidatesSnapshot: decision.Candidates,
		Status:             status,
		ErrorReason:        reason,
		LatencyMs:          latencyMs,
	})
	if err != nil {
		log.Error("failed to persist payment attempt", logger.Err(err))
	}
}

func errReason(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
