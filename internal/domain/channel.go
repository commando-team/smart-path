package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	CircuitClosed   = "closed"
	CircuitOpen     = "open"
	CircuitHalfOpen = "half_open"
)

type Channel struct {
	Id                  uuid.UUID  `json:"id"`
	Name                string     `json:"name"`
	IsActive            bool       `json:"isActive"`
	FeePercent          int64      `json:"feePercent"`
	SuccessPercent      int64      `json:"successPercent"`
	LatencyMs           int64      `json:"latencyMs"`
	TotalRequests       int64      `json:"totalRequests"`
	FailedRequests      int64      `json:"failedRequests"`
	ConsecutiveFailures int64      `json:"consecutiveFailures"`
	CircuitState        string     `json:"circuitState"`
	DisabledUntil       *time.Time `json:"disabledUntil,omitempty"`
	AvailableFrom       *string    `json:"availableFrom,omitempty"`
	AvailableTo         *string    `json:"availableTo,omitempty"`
}
