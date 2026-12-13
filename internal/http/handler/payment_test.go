package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commando-team/smart-path/internal/db"
	"github.com/commando-team/smart-path/internal/domain"
	"github.com/commando-team/smart-path/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
)

// Заглушка вместо настоящего сервиса платежей.
type fakePaymentService struct {
	paymentID      uuid.UUID
	payResult      *service.PayResult
	payment        *db.Payment
	payments       []db.Payment
	attempts       []domain.PaymentAttempt
	err            error
	payCalled      bool
	getCalled      bool
	listCalled     bool
	attemptsCalled bool
	gotID          uuid.UUID
	gotIdemKey     string
	gotStrategy    string
	gotLimit       int32
}

func (f *fakePaymentService) Pay(
	ctx context.Context,
	userID uuid.UUID,
	amount int64,
	idempotencyKey string,
	strategy string,
) (*service.PayResult, error) {
	f.payCalled = true
	f.gotIdemKey = idempotencyKey
	f.gotStrategy = strategy
	if f.err != nil {
		return nil, f.err
	}
	if f.payResult != nil {
		return f.payResult, nil
	}
	return &service.PayResult{
		PaymentID: f.paymentID,
		Status:    db.PaymentStatusPending,
		Created:   true,
	}, nil
}

func (f *fakePaymentService) GetPayment(
	ctx context.Context,
	paymentID uuid.UUID,
) (*db.Payment, error) {
	f.getCalled = true
	f.gotID = paymentID
	return f.payment, f.err
}

func (f *fakePaymentService) ListPayments(
	ctx context.Context,
	limit int32,
) ([]db.Payment, error) {
	f.listCalled = true
	f.gotLimit = limit
	return f.payments, f.err
}

func (f *fakePaymentService) GetPaymentAttempts(
	ctx context.Context,
	paymentID uuid.UUID,
) ([]domain.PaymentAttempt, error) {
	f.attemptsCalled = true
	f.gotID = paymentID
	return f.attempts, f.err
}

func newTestRouter(svc *fakePaymentService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := NewApiHandler(log, svc)
	router := gin.New()
	router.POST("/payment", h.Pay)
	router.GET("/payments", h.ListPayments)
	router.GET("/payment/:id", h.GetPayment)
	router.GET("/payment/:id/attempts", h.GetPaymentAttempts)
	return router
}

func TestPayAPI_InvalidFields(t *testing.T) {
	userID := uuid.New().String()
	tests := []struct {
		name string
		body string
	}{
		{"missing user ID", `{"amount":1000}`},
		{"invalid user ID", `{"userId":"not-a-uuid","amount":1000}`},
		{"missing amount", `{"userId":"` + userID + `"}`},
		{"zero amount", `{"userId":"` + userID + `","amount":0}`},
		{"negative amount", `{"userId":"` + userID + `","amount":-1}`},
		{"amount is a string", `{"userId":"` + userID + `","amount":"1000"}`},
		{"invalid strategy", `{"userId":"` + userID + `","amount":1000,"strategy":"unknown"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakePaymentService{}
			router := newTestRouter(svc)
			req := httptest.NewRequest(http.MethodPost, "/payment", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.False(t, svc.payCalled, "invalid request must not reach the service")
		})
	}
}

func TestPayAPI_ServiceError(t *testing.T) {
	svc := &fakePaymentService{err: errors.New("service failed")}
	router := newTestRouter(svc)
	body := `{"userId":"` + uuid.New().String() + `","amount":1000}`
	req := httptest.NewRequest(http.MethodPost, "/payment", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.True(t, svc.payCalled)
}

func TestListPaymentsAPI(t *testing.T) {
	id := uuid.New()
	userID := uuid.New()
	payments := []db.Payment{
		{ID: id, UserID: userID, Amount: 1000, Status: db.PaymentStatusSuccess},
	}

	tests := []struct {
		name       string
		path       string
		service    *fakePaymentService
		wantStatus int
		wantCall   bool
		wantLimit  int32
	}{
		{"default limit", "/payments", &fakePaymentService{payments: payments}, http.StatusOK, true, 50},
		{"custom limit", "/payments?limit=10", &fakePaymentService{payments: payments}, http.StatusOK, true, 10},
		{"zero limit", "/payments?limit=0", &fakePaymentService{}, http.StatusBadRequest, false, 0},
		{"too large limit", "/payments?limit=201", &fakePaymentService{}, http.StatusBadRequest, false, 0},
		{"non-numeric limit", "/payments?limit=abc", &fakePaymentService{}, http.StatusBadRequest, false, 0},
		{"service error", "/payments", &fakePaymentService{err: errors.New("db error")}, http.StatusInternalServerError, true, 50},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newTestRouter(tc.service)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.Equal(t, tc.wantCall, tc.service.listCalled)
			if tc.wantCall {
				assert.Equal(t, tc.wantLimit, tc.service.gotLimit)
			}
			if tc.wantStatus == http.StatusOK {
				assert.Contains(t, rec.Body.String(), id.String())
			}
		})
	}
}

func TestGetPaymentAPI(t *testing.T) {
	id := uuid.New()
	payment := &db.Payment{ID: id, UserID: uuid.New(), Amount: 1000, Status: db.PaymentStatusPending}
	tests := []struct {
		name       string
		path       string
		service    *fakePaymentService
		wantStatus int
		wantCall   bool
	}{
		{"success", "/payment/" + id.String(), &fakePaymentService{payment: payment}, http.StatusOK, true},
		{"invalid ID", "/payment/not-a-uuid", &fakePaymentService{}, http.StatusBadRequest, false},
		{"not found", "/payment/" + id.String(), &fakePaymentService{err: pgx.ErrNoRows}, http.StatusNotFound, true},
		{"service error", "/payment/" + id.String(), &fakePaymentService{err: errors.New("service failed")}, http.StatusInternalServerError, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newTestRouter(tc.service)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.Equal(t, tc.wantCall, tc.service.getCalled)
			if tc.wantCall {
				assert.Equal(t, id, tc.service.gotID)
			}
			if tc.wantStatus == http.StatusOK {
				assert.JSONEq(t, `{"ID":"`+id.String()+`","UserID":"`+payment.UserID.String()+`","Amount":1000,"Status":"pending"}`, rec.Body.String())
			}
		})
	}
}

func TestGetPaymentAttemptsAPI(t *testing.T) {
	paymentID := uuid.New()
	channelID := uuid.New()
	attempts := []domain.PaymentAttempt{
		{
			ID:              uuid.New(),
			PaymentID:       paymentID,
			AttemptNumber:   1,
			ChannelID:       &channelID,
			ChannelName:     "T-Bank",
			Strategy:        "smart",
			SelectionReason: "selected T-Bank via smart strategy",
			Status:          "success",
			LatencyMs:       100,
		},
	}

	tests := []struct {
		name       string
		path       string
		service    *fakePaymentService
		wantStatus int
		wantCall   bool
	}{
		{"success", "/payment/" + paymentID.String() + "/attempts", &fakePaymentService{attempts: attempts}, http.StatusOK, true},
		{"invalid ID", "/payment/not-a-uuid/attempts", &fakePaymentService{}, http.StatusBadRequest, false},
		{"not found", "/payment/" + paymentID.String() + "/attempts", &fakePaymentService{err: pgx.ErrNoRows}, http.StatusNotFound, true},
		{"service error", "/payment/" + paymentID.String() + "/attempts", &fakePaymentService{err: errors.New("db error")}, http.StatusInternalServerError, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newTestRouter(tc.service)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.Equal(t, tc.wantCall, tc.service.attemptsCalled)
			if tc.wantCall {
				assert.Equal(t, paymentID, tc.service.gotID)
			}
			if tc.wantStatus == http.StatusOK {
				assert.Contains(t, rec.Body.String(), "selected T-Bank via smart strategy")
			}
		})
	}
}

func TestPayAPI_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	expectedPaymentID := uuid.New()
	svc := &fakePaymentService{
		paymentID: expectedPaymentID,
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	apiHandler := NewApiHandler(log, svc)

	router := gin.New()
	router.POST("/payment", apiHandler.Pay)

	userID := uuid.New()
	body := `{"userId":"` + userID.String() + `","amount":1000,"strategy":"cheap"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/payment",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Contains(t, rec.Body.String(), expectedPaymentID.String())
	assert.Contains(t, rec.Body.String(), `"status":"PENDING"`)
	assert.Equal(t, "cheap", svc.gotStrategy)
}

func TestPayAPI_Idempotency(t *testing.T) {
	existingID := uuid.New()

	t.Run("duplicate request returns 200 OK with existing payment", func(t *testing.T) {
		svc := &fakePaymentService{
			payResult: &service.PayResult{
				PaymentID: existingID,
				Status:    db.PaymentStatusSuccess,
				Created:   false,
			},
		}
		router := newTestRouter(svc)

		body := `{"userId":"` + uuid.New().String() + `","amount":1000}`
		req := httptest.NewRequest(http.MethodPost, "/payment", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "order-123")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "order-123", svc.gotIdemKey)
		assert.JSONEq(t, `{"paymentId":"`+existingID.String()+`","status":"SUCCESS"}`, rec.Body.String())
	})

	t.Run("idempotency key in JSON body is accepted", func(t *testing.T) {
		newID := uuid.New()
		svc := &fakePaymentService{paymentID: newID}
		router := newTestRouter(svc)

		body := `{"userId":"` + uuid.New().String() + `","amount":1000,"idempotencyKey":"body-key-1"}`
		req := httptest.NewRequest(http.MethodPost, "/payment", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Equal(t, "body-key-1", svc.gotIdemKey)
	})

	t.Run("conflicting parameters for same key returns 409 Conflict", func(t *testing.T) {
		svc := &fakePaymentService{err: service.ErrIdempotencyConflict}
		router := newTestRouter(svc)

		body := `{"userId":"` + uuid.New().String() + `","amount":2000}`
		req := httptest.NewRequest(http.MethodPost, "/payment", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "order-123")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
	})

	t.Run("mismatched header and body keys returns 400 BadRequest", func(t *testing.T) {
		svc := &fakePaymentService{}
		router := newTestRouter(svc)

		body := `{"userId":"` + uuid.New().String() + `","amount":1000,"idempotencyKey":"key-1"}`
		req := httptest.NewRequest(http.MethodPost, "/payment", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "key-2")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.False(t, svc.payCalled)
	})
}

func TestPayAPI_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &fakePaymentService{
		paymentID: uuid.New(),
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	apiHandler := NewApiHandler(log, svc)

	router := gin.New()
	router.POST("/payment", apiHandler.Pay)

	req := httptest.NewRequest(
		http.MethodPost,
		"/payment",
		strings.NewReader(`{"amount":`),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
