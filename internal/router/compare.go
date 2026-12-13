package router

import (
	"math/rand"
	"time"

	"github.com/commando-team/smart-path/internal/domain"
	"github.com/google/uuid"
)

type StrategyMetrics struct {
	Strategy           RoutingStrategy `json:"strategy"`
	SuccessCount       int             `json:"successCount"`
	FailureCount       int             `json:"failureCount"`
	SuccessRatePercent float64         `json:"successRatePercent"`
	TotalAttempts      int             `json:"totalAttempts"`
	RetriesCount       int             `json:"retriesCount"`
	TotalFeeAmount     int64           `json:"totalFeeAmount"`
	AvgFeePercent      float64         `json:"avgFeePercent"`
	AvgLatencyMs       float64         `json:"avgLatencyMs"`
}

type ComparisonReport struct {
	EventsCount int             `json:"eventsCount"`
	Amount      int64           `json:"amount"`
	Seed        int64           `json:"seed"`
	Cheap       StrategyMetrics `json:"cheap"`
	Smart       StrategyMetrics `json:"smart"`
}

type channelOutcome struct {
	roll      int
	failRoll  int
	checkRoll int
}

type simulatedEvent struct {
	outcomes map[uuid.UUID]channelOutcome
}

func CompareStrategies(
	channels []*domain.Channel,
	eventsCount int,
	amount int64,
	seed int64,
	now time.Time,
) ComparisonReport {
	if eventsCount <= 0 {
		eventsCount = 100
	}
	if amount <= 0 {
		amount = 1000
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	rng := rand.New(rand.NewSource(seed))
	events := make([]simulatedEvent, eventsCount)
	trueSuccess := make(map[uuid.UUID]int64, len(channels))
	for _, ch := range channels {
		trueSuccess[ch.Id] = ch.SuccessPercent
	}

	for i := range events {
		outcomes := make(map[uuid.UUID]channelOutcome, len(channels))
		for _, ch := range channels {
			outcomes[ch.Id] = channelOutcome{
				roll:      rng.Intn(100) + 1,
				failRoll:  rng.Intn(100),
				checkRoll: rng.Intn(2),
			}
		}
		events[i] = simulatedEvent{outcomes: outcomes}
	}

	return ComparisonReport{
		EventsCount: eventsCount,
		Amount:      amount,
		Seed:        seed,
		Cheap:       simulateStrategyStream(channels, StrategyCheap, events, trueSuccess, amount, now.UTC()),
		Smart:       simulateStrategyStream(channels, StrategySmart, events, trueSuccess, amount, now.UTC()),
	}
}

func simulateStrategyStream(
	baseChannels []*domain.Channel,
	strategy RoutingStrategy,
	events []simulatedEvent,
	trueSuccess map[uuid.UUID]int64,
	amount int64,
	startNow time.Time,
) StrategyMetrics {
	simChannels := cloneChannels(baseChannels)
	metrics := StrategyMetrics{Strategy: strategy}

	var totalFeePercentSum int64
	var totalLatencyMs int64
	simNow := startNow

	for _, ev := range events {
		tried := make(map[string]bool)
		var eventLatency int64
		var attemptsForEvent int

		for {
			refreshCircuitStates(simChannels, simNow)

			decision := SelectChannelAt(simChannels, strategy, tried, simNow)
			ch := decision.Selected
			if ch == nil {
				metrics.FailureCount++
				totalLatencyMs += eventLatency
				break
			}

			attemptsForEvent++
			if attemptsForEvent > 1 {
				metrics.RetriesCount++
			}
			metrics.TotalAttempts++
			tried[ch.Id.String()] = true

			latencyMs := ch.LatencyMs
			if latencyMs < 0 {
				latencyMs = 0
			}
			simNow = simNow.Add(time.Duration(latencyMs) * time.Millisecond)
			eventLatency += latencyMs

			outcome := ev.outcomes[ch.Id]
			if int64(outcome.roll) <= trueSuccess[ch.Id] {
				applySimulatedAttempt(ch, true, latencyMs, simNow)
				metrics.SuccessCount++
				metrics.TotalFeeAmount += (amount * ch.FeePercent) / 100
				totalFeePercentSum += ch.FeePercent
				totalLatencyMs += eventLatency
				break
			}

			switch {
			case outcome.failRoll < 50:
				applySimulatedAttempt(ch, false, latencyMs, simNow)
			case outcome.failRoll < 80:
				eventLatency += 50
				simNow = simNow.Add(50 * time.Millisecond)
				if outcome.checkRoll == 0 {
					applySimulatedAttempt(ch, true, latencyMs, simNow)
					metrics.SuccessCount++
					metrics.TotalFeeAmount += (amount * ch.FeePercent) / 100
					totalFeePercentSum += ch.FeePercent
					totalLatencyMs += eventLatency
					goto nextEvent
				}
				applySimulatedAttempt(ch, false, latencyMs, simNow)
			default:
				applySimulatedAttempt(ch, true, latencyMs, simNow)
				metrics.FailureCount++
				totalLatencyMs += eventLatency
				goto nextEvent
			}
		}

	nextEvent:
	}

	totalEvents := len(events)
	if totalEvents > 0 {
		metrics.SuccessRatePercent = float64(metrics.SuccessCount) * 100 / float64(totalEvents)
		metrics.AvgLatencyMs = float64(totalLatencyMs) / float64(totalEvents)
	}
	if metrics.SuccessCount > 0 {
		metrics.AvgFeePercent = float64(totalFeePercentSum) / float64(metrics.SuccessCount)
	}

	return metrics
}

func cloneChannels(src []*domain.Channel) []*domain.Channel {
	cloned := make([]*domain.Channel, 0, len(src))
	for _, ch := range src {
		cp := *ch
		if ch.DisabledUntil != nil {
			t := *ch.DisabledUntil
			cp.DisabledUntil = &t
		}
		if ch.AvailableFrom != nil {
			v := *ch.AvailableFrom
			cp.AvailableFrom = &v
		}
		if ch.AvailableTo != nil {
			v := *ch.AvailableTo
			cp.AvailableTo = &v
		}
		cloned = append(cloned, &cp)
	}
	return cloned
}

func refreshCircuitStates(channels []*domain.Channel, now time.Time) {
	for _, ch := range channels {
		if ch.CircuitState == domain.CircuitOpen && ch.DisabledUntil != nil && !ch.DisabledUntil.After(now) {
			ch.CircuitState = domain.CircuitHalfOpen
		}
	}
}

func applySimulatedAttempt(ch *domain.Channel, success bool, latencyMs int64, now time.Time) {
	ch.TotalRequests++
	if ch.LatencyMs <= 0 {
		ch.LatencyMs = latencyMs
	} else {
		ch.LatencyMs = (70*ch.LatencyMs + 30*latencyMs) / 100
	}

	if success {
		ch.ConsecutiveFailures = 0
		ch.CircuitState = domain.CircuitClosed
		ch.DisabledUntil = nil
		ch.SuccessPercent = (80*ch.SuccessPercent + 20*100) / 100
	} else {
		ch.FailedRequests++
		ch.ConsecutiveFailures++
		ch.SuccessPercent = (80*ch.SuccessPercent + 20*0) / 100
		if ch.CircuitState == domain.CircuitHalfOpen || ch.ConsecutiveFailures >= 3 {
			ch.CircuitState = domain.CircuitOpen
			until := now.Add(30 * time.Second)
			ch.DisabledUntil = &until
		}
	}

	if ch.SuccessPercent < 0 {
		ch.SuccessPercent = 0
	}
	if ch.SuccessPercent > 100 {
		ch.SuccessPercent = 100
	}
}
