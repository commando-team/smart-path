package domain

import (
	"time"

	"github.com/google/uuid"
)

type CandidateEvaluation struct {
	ChannelID      uuid.UUID `json:"channelId"`
	ChannelName    string    `json:"channelName"`
	Eligible       bool      `json:"eligible"`
	Score          *int64    `json:"score,omitempty"`
	Reason         string    `json:"reason"`
	FeePercent     int64     `json:"feePercent"`
	SuccessPercent int64     `json:"successPercent"`
	LatencyMs      int64     `json:"latencyMs"`
	CircuitState   string    `json:"circuitState"`
}

type PaymentAttempt struct {
	ID                 uuid.UUID             `json:"id"`
	PaymentID          uuid.UUID             `json:"paymentId"`
	AttemptNumber      int32                 `json:"attemptNumber"`
	ChannelID          *uuid.UUID            `json:"channelId,omitempty"`
	ChannelName        string                `json:"channelName,omitempty"`
	Strategy           string                `json:"strategy"`
	SelectionReason    string                `json:"selectionReason"`
	CandidatesSnapshot []CandidateEvaluation `json:"candidatesSnapshot"`
	Status             string                `json:"status"`
	ErrorReason        string                `json:"errorReason,omitempty"`
	LatencyMs          int64                 `json:"latencyMs"`
	CreatedAt          time.Time             `json:"createdAt"`
}
