package retry

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"
)

// Classifier decides whether an error should be retried.
type Classifier func(error) bool

// Executor performs retries with exponential backoff and jitter.
type Executor struct {
	maxAttempts int
	baseDelay   time.Duration
	maxDelay    time.Duration
	jitterRatio float64
	isRetryable Classifier
}

// NewExecutor builds a retry executor.
func NewExecutor(
	maxAttempts int,
	baseDelay time.Duration,
	maxDelay time.Duration,
	jitterRatio float64,
	isRetryable Classifier,
) *Executor {
	return &Executor{
		maxAttempts: maxAttempts,
		baseDelay:   baseDelay,
		maxDelay:    maxDelay,
		jitterRatio: jitterRatio,
		isRetryable: isRetryable,
	}
}

// Execute runs operation with capped exponential backoff retries.
func (e *Executor) Execute(ctx context.Context, operation func() error) error {
	for attempt := 1; attempt <= e.maxAttempts; attempt++ {
		err := operation()
		if err == nil {
			return nil
		}

		if !e.isRetryable(err) {
			return fmt.Errorf("non-retryable failure (attempt=%d): %w", attempt, err)
		}

		if attempt == e.maxAttempts {
			return fmt.Errorf("retry attempts exhausted (attempts=%d): %w", attempt, err)
		}

		delay := e.backoffWithJitter(attempt)
		if err := waitWithContext(ctx, delay); err != nil {
			return fmt.Errorf("retry wait aborted: %w", err)
		}
	}

	return nil
}

func (e *Executor) backoffWithJitter(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}

	multiplier := math.Pow(2, float64(attempt-1))
	delay := time.Duration(float64(e.baseDelay) * multiplier)
	if delay > e.maxDelay {
		delay = e.maxDelay
	}

	jitterRange := int64(float64(delay) * e.jitterRatio)
	if jitterRange <= 0 {
		return delay
	}

	jitter := time.Duration(rand.Int63n(2*jitterRange+1) - jitterRange)
	jittered := delay + jitter
	if jittered < 0 {
		return 0
	}
	return jittered
}

func waitWithContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
