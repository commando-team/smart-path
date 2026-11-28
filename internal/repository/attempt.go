package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/commando-team/smart-path/internal/db"
	"github.com/commando-team/smart-path/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AttemptRepository struct {
	queries *db.Queries
}

func NewAttemptRepository(pool *pgxpool.Pool) *AttemptRepository {
	return &AttemptRepository{
		queries: db.New(pool),
	}
}

func (r *AttemptRepository) CreateAttempt(ctx context.Context, attempt domain.PaymentAttempt) error {
	snapshot, err := json.Marshal(attempt.CandidatesSnapshot)
	if err != nil {
		return fmt.Errorf("marshal candidates snapshot: %w", err)
	}

	var errReason pgtype.Text
	if attempt.ErrorReason != "" {
		errReason = pgtype.Text{String: attempt.ErrorReason, Valid: true}
	}

	_, err = r.queries.CreatePaymentAttempt(ctx, db.CreatePaymentAttemptParams{
		PaymentID:          attempt.PaymentID,
		AttemptNumber:      attempt.AttemptNumber,
		ChannelID:          attempt.ChannelID,
		ChannelName:        attempt.ChannelName,
		Strategy:           attempt.Strategy,
		SelectionReason:    attempt.SelectionReason,
		CandidatesSnapshot: snapshot,
		Status:             attempt.Status,
		ErrorReason:        errReason,
		LatencyMs:          attempt.LatencyMs,
	})
	if err != nil {
		return fmt.Errorf("create payment attempt: %w", err)
	}

	return nil
}

func (r *AttemptRepository) ListAttemptsByPaymentID(ctx context.Context, paymentID uuid.UUID) ([]domain.PaymentAttempt, error) {
	rows, err := r.queries.ListPaymentAttemptsByPaymentID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("list payment attempts: %w", err)
	}

	attempts := make([]domain.PaymentAttempt, 0, len(rows))
	for _, row := range rows {
		var candidates []domain.CandidateEvaluation
		if len(row.CandidatesSnapshot) > 0 {
			if err := json.Unmarshal(row.CandidatesSnapshot, &candidates); err != nil {
				return nil, fmt.Errorf("unmarshal candidates snapshot: %w", err)
			}
		}

		attempts = append(attempts, domain.PaymentAttempt{
			ID:                 row.ID,
			PaymentID:          row.PaymentID,
			AttemptNumber:      row.AttemptNumber,
			ChannelID:          row.ChannelID,
			ChannelName:        row.ChannelName,
			Strategy:           row.Strategy,
			SelectionReason:    row.SelectionReason,
			CandidatesSnapshot: candidates,
			Status:             row.Status,
			ErrorReason:        row.ErrorReason.String,
			LatencyMs:          row.LatencyMs,
			CreatedAt:          row.CreatedAt.Time,
		})
	}

	return attempts, nil
}
