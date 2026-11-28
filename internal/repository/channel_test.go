package repository

import (
	"testing"
	"time"

	"github.com/commando-team/smart-path/internal/db"
	"github.com/commando-team/smart-path/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
)

func TestComputeNextChannelMetrics_CircuitBreakerTransitions(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	id := uuid.New()

	t.Run("opens circuit after reaching failure threshold without disabling isActive", func(t *testing.T) {
		ch := db.Channel{
			ID:                  id,
			IsActive:            true,
			SuccessPercent:      90,
			LatencyMs:           100,
			ConsecutiveFailures: circuitFailureThreshold - 1,
			CircuitState:        domain.CircuitClosed,
		}

		params := computeNextChannelMetrics(ch, false, 200, now)

		assert.True(t, params.IsActive)
		assert.Equal(t, domain.CircuitOpen, params.CircuitState)
		assert.True(t, params.DisabledUntil.Valid)
		assert.Equal(t, now.Add(circuitCooldown), params.DisabledUntil.Time)
		assert.Equal(t, int64(circuitFailureThreshold), params.ConsecutiveFailures)
	})

	t.Run("closes circuit on successful half-open probe", func(t *testing.T) {
		ch := db.Channel{
			ID:                  id,
			IsActive:            true,
			SuccessPercent:      70,
			LatencyMs:           100,
			ConsecutiveFailures: 3,
			CircuitState:        domain.CircuitHalfOpen,
			DisabledUntil:       pgtype.Timestamptz{Time: now.Add(-time.Second), Valid: true},
		}

		params := computeNextChannelMetrics(ch, true, 120, now)

		assert.True(t, params.IsActive)
		assert.Equal(t, domain.CircuitClosed, params.CircuitState)
		assert.False(t, params.DisabledUntil.Valid)
		assert.Equal(t, int64(0), params.ConsecutiveFailures)
	})

	t.Run("reopens circuit immediately on failed half-open probe", func(t *testing.T) {
		ch := db.Channel{
			ID:                  id,
			IsActive:            true,
			SuccessPercent:      70,
			LatencyMs:           100,
			ConsecutiveFailures: 3,
			CircuitState:        domain.CircuitHalfOpen,
			DisabledUntil:       pgtype.Timestamptz{Time: now.Add(-time.Second), Valid: true},
		}

		params := computeNextChannelMetrics(ch, false, 300, now)

		assert.True(t, params.IsActive)
		assert.Equal(t, domain.CircuitOpen, params.CircuitState)
		assert.True(t, params.DisabledUntil.Valid)
		assert.Equal(t, now.Add(circuitCooldown), params.DisabledUntil.Time)
		assert.Equal(t, int64(4), params.ConsecutiveFailures)
	})
}
