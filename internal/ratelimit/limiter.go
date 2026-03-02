package ratelimit

import (
	"context"

	"golang.org/x/time/rate"
)

// Limiter wraps x/time/rate to enforce provider request throughput.
type Limiter struct {
	limiter *rate.Limiter
}

// New creates a token-bucket limiter where burst equals requests-per-second.
func New(rps int) *Limiter {
	return &Limiter{
		limiter: rate.NewLimiter(rate.Limit(rps), rps),
	}
}

// Wait blocks until one token is available or context is canceled.
func (l *Limiter) Wait(ctx context.Context) error {
	return l.limiter.Wait(ctx)
}
