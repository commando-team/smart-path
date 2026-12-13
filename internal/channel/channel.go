package channel

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"time"

	"github.com/commando-team/smart-path/internal/db"
	"github.com/commando-team/smart-path/internal/domain"
)

type ChannelResult int64

const (
	Success ChannelResult = iota
	Failure
	Timeout
	TechnicalError
	InsufficientFunds
)

var (
	ErrGatewayTimeout    = errors.New("gateway timeout")
	ErrInternalGateway   = errors.New("gateway internal error (500)")
	ErrInsufficientFunds = errors.New("insufficient client funds")
)

type Simulator struct {
	mu  sync.Mutex
	rng *rand.Rand
}

func NewSimulator() *Simulator {
	return &Simulator{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func NewDeterministicSimulator(seed int64) *Simulator {
	return &Simulator{
		rng: rand.New(rand.NewSource(seed)),
	}
}

func (s *Simulator) intn(n int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rng.Intn(n)
}

func (s *Simulator) Process(ctx context.Context, ch *domain.Channel, payment *db.Payment) (ChannelResult, error) {
	if ch.LatencyMs > 0 {
		select {
		case <-time.After(time.Duration(ch.LatencyMs) * time.Millisecond):
		case <-ctx.Done():
			return Timeout, ctx.Err()
		}
	}

	roll := s.intn(100) + 1

	if int64(roll) <= ch.SuccessPercent {
		return Success, nil
	}

	failureReasonRoll := s.intn(100)

	switch {
	case failureReasonRoll < 50:
		return TechnicalError, ErrInternalGateway

	case failureReasonRoll < 80:
		return Timeout, ErrGatewayTimeout

	default:
		return InsufficientFunds, ErrInsufficientFunds
	}
}

func (s *Simulator) CheckStatus(ctx context.Context, ch *domain.Channel, payment *db.Payment) (ChannelResult, error) {
	select {
	case <-time.After(50 * time.Millisecond):
	case <-ctx.Done():
		return Failure, ctx.Err()
	}

	if s.intn(2) == 0 {
		return Success, nil
	}
	return Failure, nil
}
