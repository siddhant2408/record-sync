package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExecuteSuccessFirstAttempt(t *testing.T) {
	exec := NewExecutor(3, time.Millisecond, 2*time.Millisecond, 0, func(err error) bool { return false })

	attempts := 0
	err := exec.Execute(context.Background(), func() error {
		attempts++
		return nil
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if attempts != 1 {
		t.Fatalf("expected 1 attempt, got %d", attempts)
	}
}

func TestExecuteRetryThenSuccess(t *testing.T) {
	tempErr := errors.New("temporary")
	exec := NewExecutor(4, time.Millisecond, 2*time.Millisecond, 0, func(err error) bool {
		return errors.Is(err, tempErr)
	})

	attempts := 0
	err := exec.Execute(context.Background(), func() error {
		attempts++
		if attempts < 3 {
			return tempErr
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected eventual success, got %v", err)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestExecuteFailFastNonRetryable(t *testing.T) {
	nonRetryableErr := errors.New("fatal")
	exec := NewExecutor(5, time.Millisecond, 2*time.Millisecond, 0, func(err error) bool {
		return false
	})

	attempts := 0
	err := exec.Execute(context.Background(), func() error {
		attempts++
		return nonRetryableErr
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if attempts != 1 {
		t.Fatalf("expected fail fast in 1 attempt, got %d", attempts)
	}
}

func TestExecuteRetryExhausted(t *testing.T) {
	tempErr := errors.New("temporary")
	exec := NewExecutor(3, time.Millisecond, 2*time.Millisecond, 0, func(err error) bool {
		return errors.Is(err, tempErr)
	})

	attempts := 0
	err := exec.Execute(context.Background(), func() error {
		attempts++
		return tempErr
	})
	if err == nil {
		t.Fatal("expected retry exhaustion error")
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestExecuteContextCancelledDuringBackoff(t *testing.T) {
	tempErr := errors.New("temporary")
	exec := NewExecutor(5, 50*time.Millisecond, 100*time.Millisecond, 0, func(err error) bool {
		return errors.Is(err, tempErr)
	})

	ctx, cancel := context.WithCancel(context.Background())
	attempts := 0
	done := make(chan error, 1)

	go func() {
		done <- exec.Execute(ctx, func() error {
			attempts++
			return tempErr
		})
	}()

	time.Sleep(5 * time.Millisecond)
	cancel()

	err := <-done
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
	if attempts < 1 {
		t.Fatalf("expected at least one attempt, got %d", attempts)
	}
}
