package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/commando-team/smart-path/internal/db"
	"github.com/commando-team/smart-path/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	circuitFailureThreshold = 3
	circuitCooldown         = 30 * time.Second
)

type ChannelRepository struct {
	queries *db.Queries
}

func NewChannelRepository(pool *pgxpool.Pool) *ChannelRepository {
	return &ChannelRepository{queries: db.New(pool)}
}

func (r *ChannelRepository) ListChannels(ctx context.Context) ([]*domain.Channel, error) {
	rows, err := r.queries.ListChannels(ctx)
	if err != nil {
		return nil, fmt.Errorf("list channels: %w", err)
	}

	result := make([]*domain.Channel, 0, len(rows))
	for _, row := range rows {
		result = append(result, toDomainChannel(row))
	}
	return result, nil
}

func (r *ChannelRepository) GetActiveChannels(ctx context.Context) ([]*domain.Channel, error) {
	rows, err := r.queries.ListActiveChannels(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active channels: %w", err)
	}

	result := make([]*domain.Channel, 0, len(rows))
	for _, row := range rows {
		if row.CircuitState == domain.CircuitOpen {
			claimed, claimErr := r.queries.ClaimHalfOpenChannel(ctx, row.ID)
			if claimErr != nil {
				if errors.Is(claimErr, pgx.ErrNoRows) {
					continue
				}
				return nil, fmt.Errorf("claim half-open channel: %w", claimErr)
			}
			row = claimed
		}
		result = append(result, toDomainChannel(row))
	}
	return result, nil
}

func (r *ChannelRepository) GetChannel(ctx context.Context, id uuid.UUID) (*domain.Channel, error) {
	row, err := r.queries.GetChannelByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get channel: %w", err)
	}
	return toDomainChannel(row), nil
}

func (r *ChannelRepository) CreateChannel(ctx context.Context, ch *domain.Channel) (*domain.Channel, error) {
	row, err := r.queries.CreateChannel(ctx, db.CreateChannelParams{
		Name:           ch.Name,
		IsActive:       ch.IsActive,
		FeePercent:     ch.FeePercent,
		SuccessPercent: ch.SuccessPercent,
		LatencyMs:      ch.LatencyMs,
		AvailableFrom:  toPgText(ch.AvailableFrom),
		AvailableTo:    toPgText(ch.AvailableTo),
	})
	if err != nil {
		return nil, fmt.Errorf("create channel: %w", err)
	}
	return toDomainChannel(row), nil
}

func (r *ChannelRepository) UpdateChannel(ctx context.Context, ch *domain.Channel) (*domain.Channel, error) {
	row, err := r.queries.UpdateChannel(ctx, db.UpdateChannelParams{
		ID:             ch.Id,
		Name:           ch.Name,
		IsActive:       ch.IsActive,
		FeePercent:     ch.FeePercent,
		SuccessPercent: ch.SuccessPercent,
		LatencyMs:      ch.LatencyMs,
		AvailableFrom:  toPgText(ch.AvailableFrom),
		AvailableTo:    toPgText(ch.AvailableTo),
	})
	if err != nil {
		return nil, fmt.Errorf("update channel: %w", err)
	}
	return toDomainChannel(row), nil
}

func (r *ChannelRepository) RecordAttempt(ctx context.Context, channelID uuid.UUID, success bool, latencyMs int64) error {
	ch, err := r.queries.GetChannelByID(ctx, channelID)
	if err != nil {
		return fmt.Errorf("get channel for metrics update: %w", err)
	}

	params := computeNextChannelMetrics(ch, success, latencyMs, time.Now().UTC())
	return r.queries.UpdateChannelMetrics(ctx, params)
}

func computeNextChannelMetrics(ch db.Channel, success bool, latencyMs int64, now time.Time) db.UpdateChannelMetricsParams {
	totalReq := ch.TotalRequests + 1
	failedReq := ch.FailedRequests
	consecutiveFail := ch.ConsecutiveFailures
	circuitState := ch.CircuitState
	if circuitState == "" {
		circuitState = domain.CircuitClosed
	}
	disabledUntil := ch.DisabledUntil

	newLatency := ch.LatencyMs
	if newLatency <= 0 {
		newLatency = latencyMs
	} else {
		newLatency = (70*ch.LatencyMs + 30*latencyMs) / 100
	}

	var newSuccessPercent int64
	if success {
		consecutiveFail = 0
		circuitState = domain.CircuitClosed
		disabledUntil = pgtype.Timestamptz{Valid: false}
		newSuccessPercent = (80*ch.SuccessPercent + 20*100) / 100
	} else {
		failedReq++
		consecutiveFail++
		newSuccessPercent = (80*ch.SuccessPercent + 20*0) / 100
		if circuitState == domain.CircuitHalfOpen || consecutiveFail >= circuitFailureThreshold {
			circuitState = domain.CircuitOpen
			disabledUntil = pgtype.Timestamptz{
				Time:  now.Add(circuitCooldown),
				Valid: true,
			}
		}
	}

	if newSuccessPercent < 0 {
		newSuccessPercent = 0
	}
	if newSuccessPercent > 100 {
		newSuccessPercent = 100
	}

	return db.UpdateChannelMetricsParams{
		ID:                  ch.ID,
		TotalRequests:       totalReq,
		FailedRequests:      failedReq,
		ConsecutiveFailures: consecutiveFail,
		SuccessPercent:      newSuccessPercent,
		LatencyMs:           newLatency,
		IsActive:            ch.IsActive,
		CircuitState:        circuitState,
		DisabledUntil:       disabledUntil,
	}
}

func toPgText(v *string) pgtype.Text {
	if v == nil || *v == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func toDomainChannel(c db.Channel) *domain.Channel {
	var disabledUntil *time.Time
	if c.DisabledUntil.Valid {
		t := c.DisabledUntil.Time
		disabledUntil = &t
	}

	var availableFrom *string
	if c.AvailableFrom.Valid {
		v := c.AvailableFrom.String
		availableFrom = &v
	}

	var availableTo *string
	if c.AvailableTo.Valid {
		v := c.AvailableTo.String
		availableTo = &v
	}

	circuitState := c.CircuitState
	if circuitState == "" {
		circuitState = domain.CircuitClosed
	}

	return &domain.Channel{
		Id:                  c.ID,
		Name:                c.Name,
		IsActive:            c.IsActive,
		FeePercent:          c.FeePercent,
		SuccessPercent:      c.SuccessPercent,
		LatencyMs:           c.LatencyMs,
		TotalRequests:       c.TotalRequests,
		FailedRequests:      c.FailedRequests,
		ConsecutiveFailures: c.ConsecutiveFailures,
		CircuitState:        circuitState,
		DisabledUntil:       disabledUntil,
		AvailableFrom:       availableFrom,
		AvailableTo:         availableTo,
	}
}
