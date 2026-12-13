package router

import (
	"testing"
	"time"

	"github.com/commando-team/smart-path/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCompareStrategies_DeterministicAndComparable(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)

	channels := []*domain.Channel{
		{
			Id:             uuid.New(),
			Name:           "Cheap-Unreliable",
			IsActive:       true,
			FeePercent:     0,
			SuccessPercent: 40,
			LatencyMs:      600,
			CircuitState:   domain.CircuitClosed,
		},
		{
			Id:             uuid.New(),
			Name:           "Smart-Reliable",
			IsActive:       true,
			FeePercent:     2,
			SuccessPercent: 99,
			LatencyMs:      50,
			CircuitState:   domain.CircuitClosed,
		},
	}

	report1 := CompareStrategies(channels, 100, 1000, 42, now)
	report2 := CompareStrategies(channels, 100, 1000, 42, now)

	assert.Equal(t, report1, report2, "comparison with the same seed must be deterministic")
	assert.Equal(t, 100, report1.EventsCount)
	assert.Equal(t, 100, report1.Cheap.SuccessCount+report1.Cheap.FailureCount)
	assert.Equal(t, 100, report1.Smart.SuccessCount+report1.Smart.FailureCount)
	assert.Less(t, report1.Smart.AvgLatencyMs, report1.Cheap.AvgLatencyMs)
	assert.Less(t, report1.Smart.RetriesCount, report1.Cheap.RetriesCount)
}
