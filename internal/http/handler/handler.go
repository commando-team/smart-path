package handler

import (
	"context"
	"log/slog"

	"github.com/commando-team/smart-path/internal/db"
	"github.com/commando-team/smart-path/internal/domain"
	"github.com/commando-team/smart-path/internal/service"
	"github.com/google/uuid"
)

type PaymentService interface {
	Pay(ctx context.Context, userID uuid.UUID, amount int64, idempotencyKey string, strategy string) (*service.PayResult, error)
	GetPayment(ctx context.Context, paymentID uuid.UUID) (*db.Payment, error)
	ListPayments(ctx context.Context, limit int32) ([]db.Payment, error)
	GetPaymentAttempts(ctx context.Context, paymentID uuid.UUID) ([]domain.PaymentAttempt, error)
}

type ApiHandler struct {
	log     *slog.Logger
	payment PaymentService
}

func NewApiHandler(log *slog.Logger, payment PaymentService) *ApiHandler {
	return &ApiHandler{
		log:     log,
		payment: payment,
	}
}
