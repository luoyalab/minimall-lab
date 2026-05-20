package kit

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/sony/gobreaker"
)

type CircuitBreaker struct {
	mu       sync.Mutex
	breakers map[string]*gobreaker.CircuitBreaker
}

func NewCircuitBreaker() *CircuitBreaker {
	return &CircuitBreaker{breakers: make(map[string]*gobreaker.CircuitBreaker)}
}

func (cb *CircuitBreaker) Execute(service string, fn func() (any, error)) (any, error) {
	cb.mu.Lock()
	breaker, ok := cb.breakers[service]
	if !ok {
		breaker = gobreaker.NewCircuitBreaker(gobreaker.Settings{
			Name:        fmt.Sprintf("minimall-%s", service),
			MaxRequests: 3,
			Interval:    10 * time.Second,
			Timeout:     30 * time.Second,
			ReadyToTrip: func(counts gobreaker.Counts) bool {
				return counts.ConsecutiveFailures >= 5
			},
			OnStateChange: func(name string, from, to gobreaker.State) {
				slog.Warn("circuit breaker state change",
					"service", service,
					"from", from.String(),
					"to", to.String(),
				)
			},
		})
		cb.breakers[service] = breaker
	}
	cb.mu.Unlock()
	return breaker.Execute(fn)
}
