package router

import (
	"testing"
	"time"

	"github.com/commando-team/smart-path/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelectChannelAt_ExplainsCandidatesAndSelection(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	future := now.Add(20 * time.Second)
	past := now.Add(-5 * time.Second)

	triedID := uuid.New()
	openID := uuid.New()
	recoveredID := uuid.New()
	bestID := uuid.New()

	channels := []*domain.Channel{
		{
			Id:             triedID,
			Name:           "Tried-Bank",
			IsActive:       true,
			FeePercent:     0,
			SuccessPercent: 100,
			LatencyMs:      50,
			CircuitState:   domain.CircuitClosed,
		},
		{
			Id:             openID,
			Name:           "Broken-Bank",
			IsActive:       true,
			FeePercent:     0,
			SuccessPercent: 100,
			LatencyMs:      50,
			CircuitState:   domain.CircuitOpen,
			DisabledUntil:  &future,
		},
		{
			Id:             recoveredID,
			Name:           "Recovered-Bank",
			IsActive:       true,
			FeePercent:     5,
			SuccessPercent: 90,
			LatencyMs:      200,
			CircuitState:   domain.CircuitOpen,
			DisabledUntil:  &past,
		},
		{
			Id:             bestID,
			Name:           "T-Bank",
			IsActive:       true,
			FeePercent:     1,
			SuccessPercent: 99,
			LatencyMs:      100,
			CircuitState:   domain.CircuitClosed,
		},
	}

	tried := map[string]bool{triedID.String(): true}
	decision := SelectChannelAt(channels, StrategySmart, tried, now)

	require.NotNil(t, decision.Selected)
	assert.Equal(t, bestID, decision.Selected.Id)
	assert.Contains(t, decision.Reason, "selected T-Bank via smart strategy")
	require.Len(t, decision.Candidates, 4)

	assert.False(t, decision.Candidates[0].Eligible)
	assert.Contains(t, decision.Candidates[0].Reason, "already tried")

	assert.False(t, decision.Candidates[1].Eligible)
	assert.Contains(t, decision.Candidates[1].Reason, "circuit breaker open")

	assert.True(t, decision.Candidates[2].Eligible)
	assert.NotNil(t, decision.Candidates[2].Score)

	assert.True(t, decision.Candidates[3].Eligible)
	assert.NotNil(t, decision.Candidates[3].Score)
}

func TestSelectChannelAt_AvailabilityWindow(t *testing.T) {
	dayFrom := "09:00"
	dayTo := "18:00"
	nightFrom := "22:00"
	nightTo := "06:00"

	dayChannel := &domain.Channel{
		Id:             uuid.New(),
		Name:           "Day-Bank",
		IsActive:       true,
		FeePercent:     0,
		SuccessPercent: 99,
		LatencyMs:      50,
		AvailableFrom:  &dayFrom,
		AvailableTo:    &dayTo,
	}
	nightChannel := &domain.Channel{
		Id:             uuid.New(),
		Name:           "Night-Bank",
		IsActive:       true,
		FeePercent:     2,
		SuccessPercent: 95,
		LatencyMs:      100,
		AvailableFrom:  &nightFrom,
		AvailableTo:    &nightTo,
	}

	t.Run("selects daytime channel during day window and skips night channel", func(t *testing.T) {
		noon := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
		decision := SelectChannelAt([]*domain.Channel{dayChannel, nightChannel}, StrategySmart, nil, noon)

		require.NotNil(t, decision.Selected)
		assert.Equal(t, dayChannel.Id, decision.Selected.Id)
		assert.False(t, decision.Candidates[1].Eligible)
		assert.Contains(t, decision.Candidates[1].Reason, "outside availability window")
	})

	t.Run("selects overnight channel at 02:00 UTC and skips daytime channel", func(t *testing.T) {
		night := time.Date(2026, 11, 28, 2, 0, 0, 0, time.UTC)
		decision := SelectChannelAt([]*domain.Channel{dayChannel, nightChannel}, StrategySmart, nil, night)

		require.NotNil(t, decision.Selected)
		assert.Equal(t, nightChannel.Id, decision.Selected.Id)
		assert.False(t, decision.Candidates[0].Eligible)
		assert.Contains(t, decision.Candidates[0].Reason, "outside availability window")
	})
}
