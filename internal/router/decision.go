package router

import (
	"fmt"
	"time"

	"github.com/commando-team/smart-path/internal/domain"
)

type RoutingDecision struct {
	Selected   *domain.Channel
	Strategy   RoutingStrategy
	Reason     string
	Candidates []domain.CandidateEvaluation
}

func SelectChannel(channels []*domain.Channel, strategy RoutingStrategy, tried map[string]bool) RoutingDecision {
	return SelectChannelAt(channels, strategy, tried, time.Now().UTC())
}

func SelectChannelAt(
	channels []*domain.Channel,
	strategy RoutingStrategy,
	tried map[string]bool,
	now time.Time,
) RoutingDecision {
	decision := RoutingDecision{
		Strategy:   strategy,
		Candidates: make([]domain.CandidateEvaluation, 0, len(channels)),
	}

	var best *domain.Channel
	var bestScore int64
	var eligibleCount int

	for _, ch := range channels {
		circuitState := ch.CircuitState
		if circuitState == "" {
			circuitState = domain.CircuitClosed
		}

		eval := domain.CandidateEvaluation{
			ChannelID:      ch.Id,
			ChannelName:    ch.Name,
			FeePercent:     ch.FeePercent,
			SuccessPercent: ch.SuccessPercent,
			LatencyMs:      ch.LatencyMs,
			CircuitState:   circuitState,
		}

		if tried != nil && tried[ch.Id.String()] {
			eval.Reason = "skipped: already tried for this payment"
			decision.Candidates = append(decision.Candidates, eval)
			continue
		}
		if !ch.IsActive {
			eval.Reason = "skipped: channel is inactive"
			decision.Candidates = append(decision.Candidates, eval)
			continue
		}
		if !isWithinAvailabilityWindow(ch.AvailableFrom, ch.AvailableTo, now) {
			eval.Reason = fmt.Sprintf("skipped: outside availability window (%s-%s UTC)", *ch.AvailableFrom, *ch.AvailableTo)
			decision.Candidates = append(decision.Candidates, eval)
			continue
		}
		if circuitState == domain.CircuitOpen && ch.DisabledUntil != nil && ch.DisabledUntil.After(now) {
			eval.Reason = fmt.Sprintf("skipped: circuit breaker open until %s", ch.DisabledUntil.Format(time.RFC3339))
			decision.Candidates = append(decision.Candidates, eval)
			continue
		}

		var score int64
		switch strategy {
		case StrategyCheap:
			score = ch.FeePercent
			eval.Reason = fmt.Sprintf("eligible: fee=%d%%", ch.FeePercent)
		default:
			score = calculateScore(ch)
			eval.Reason = fmt.Sprintf(
				"eligible: score=%d (fee=%d%%, latency=%dms, failureRate=%d%%)",
				score, ch.FeePercent, ch.LatencyMs, 100-ch.SuccessPercent,
			)
		}

		eval.Eligible = true
		eval.Score = &score
		decision.Candidates = append(decision.Candidates, eval)
		eligibleCount++

		if best == nil || isBetterCandidate(ch, score, best, bestScore, strategy) {
			best = ch
			bestScore = score
		}
	}

	if best == nil {
		decision.Reason = "no eligible channels available"
		return decision
	}

	decision.Selected = best
	decision.Reason = fmt.Sprintf(
		"selected %s via %s strategy (score=%d among %d eligible candidates)",
		best.Name, strategy, bestScore, eligibleCount,
	)
	return decision
}

func isWithinAvailabilityWindow(from, to *string, now time.Time) bool {
	if from == nil || to == nil || *from == "" || *to == "" {
		return true
	}

	fromT, err := time.Parse("15:04", *from)
	if err != nil {
		return true
	}
	toT, err := time.Parse("15:04", *to)
	if err != nil {
		return true
	}

	utcNow := now.UTC()
	curMin := utcNow.Hour()*60 + utcNow.Minute()
	fromMin := fromT.Hour()*60 + fromT.Minute()
	toMin := toT.Hour()*60 + toT.Minute()

	if fromMin <= toMin {
		return curMin >= fromMin && curMin <= toMin
	}
	return curMin >= fromMin || curMin <= toMin
}

func isBetterCandidate(candidate *domain.Channel, candidateScore int64, currentBest *domain.Channel, bestScore int64, strategy RoutingStrategy) bool {
	if candidateScore != bestScore {
		return candidateScore < bestScore
	}
	if strategy == StrategyCheap {
		if candidate.LatencyMs != currentBest.LatencyMs {
			return candidate.LatencyMs < currentBest.LatencyMs
		}
		return candidate.SuccessPercent > currentBest.SuccessPercent
	}
	return false
}
