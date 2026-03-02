package processor

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"record-sync/internal/crm"
	"record-sync/internal/models"
	"record-sync/internal/ratelimit"
	"record-sync/internal/retry"
	"record-sync/internal/validation"
)

type stubAdapter struct {
	provider string

	transformResult map[string]interface{}
	transformErr    error
	createErr       error
	updateErr       error
	deleteErr       error
	retryFailures   int

	transformCalls int
	createCalls    int
	updateCalls    int
	deleteCalls    int
	lastPayload    map[string]interface{}
}

func (s *stubAdapter) Provider() string {
	return s.provider
}

func (s *stubAdapter) Transform(basePayload map[string]interface{}) (map[string]interface{}, error) {
	s.transformCalls++
	if s.transformErr != nil {
		return nil, s.transformErr
	}
	if s.transformResult != nil {
		return s.transformResult, nil
	}
	return basePayload, nil
}

func (s *stubAdapter) Create(_ context.Context, _ string, providerPayload map[string]interface{}) error {
	s.createCalls++
	s.lastPayload = providerPayload
	if s.retryFailures > 0 {
		s.retryFailures--
		return crm.Retryable(errors.New("temporary provider failure"))
	}
	return s.createErr
}

func (s *stubAdapter) Update(_ context.Context, _ string, providerPayload map[string]interface{}) error {
	s.updateCalls++
	s.lastPayload = providerPayload
	return s.updateErr
}

func (s *stubAdapter) Delete(_ context.Context, _ string) error {
	s.deleteCalls++
	return s.deleteErr
}

func newTestProcessor(adapter crm.Adapter) *Processor {
	retrier := retry.NewExecutor(4, time.Millisecond, 5*time.Millisecond, 0, crm.IsRetryable)
	return New(
		map[string]crm.Adapter{"salesforce": adapter},
		map[string]*ratelimit.Limiter{"salesforce": ratelimit.New(1000)},
		retrier,
		validation.NewEventValidator(),
	)
}

func TestHandleCreate(t *testing.T) {
	adapter := &stubAdapter{provider: "salesforce", transformResult: map[string]interface{}{"sf_name": "Alice"}}
	p := newTestProcessor(adapter)

	err := p.Handle(context.Background(), &models.SyncEvent{
		RecordID: "r1",
		Provider: "salesforce",
		Action:   models.ActionCreate,
		Payload:  map[string]interface{}{"name": "Alice"},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if adapter.transformCalls != 1 || adapter.createCalls != 1 {
		t.Fatalf("expected transform+create once, got transform=%d create=%d", adapter.transformCalls, adapter.createCalls)
	}
}

func TestHandleDeleteSkipsTransform(t *testing.T) {
	adapter := &stubAdapter{provider: "salesforce"}
	p := newTestProcessor(adapter)

	err := p.Handle(context.Background(), &models.SyncEvent{
		RecordID: "r3",
		Provider: "salesforce",
		Action:   models.ActionDelete,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if adapter.deleteCalls != 1 {
		t.Fatalf("expected delete once, got %d", adapter.deleteCalls)
	}
	if adapter.transformCalls != 0 {
		t.Fatalf("expected no transform call, got %d", adapter.transformCalls)
	}
}

func TestHandleValidationFailureStopsProcessing(t *testing.T) {
	adapter := &stubAdapter{provider: "salesforce"}
	p := newTestProcessor(adapter)

	err := p.Handle(context.Background(), &models.SyncEvent{RecordID: "r4", Provider: "salesforce"})
	if err == nil {
		t.Fatal("expected validation error")
	}

	if adapter.transformCalls+adapter.createCalls+adapter.updateCalls+adapter.deleteCalls != 0 {
		t.Fatalf("expected no adapter calls, got transform=%d create=%d update=%d delete=%d", adapter.transformCalls, adapter.createCalls, adapter.updateCalls, adapter.deleteCalls)
	}
}

func TestHandleRetryableEventuallySucceeds(t *testing.T) {
	adapter := &stubAdapter{
		provider:        "salesforce",
		transformResult: map[string]interface{}{"sf_name": "Alice"},
		retryFailures:   2,
	}
	p := newTestProcessor(adapter)

	err := p.Handle(context.Background(), &models.SyncEvent{
		RecordID: "r5",
		Provider: "salesforce",
		Action:   models.ActionCreate,
		Payload:  map[string]interface{}{"name": "Alice"},
	})
	if err != nil {
		t.Fatalf("expected success after retries, got %v", err)
	}

	if adapter.createCalls != 3 {
		t.Fatalf("expected 3 attempts, got %d", adapter.createCalls)
	}
}

func TestHandleRetryableExhausted(t *testing.T) {
	adapter := &stubAdapter{
		provider:        "salesforce",
		transformResult: map[string]interface{}{"sf_name": "Alice"},
		retryFailures:   10,
	}
	p := newTestProcessor(adapter)

	err := p.Handle(context.Background(), &models.SyncEvent{
		RecordID: "r6",
		Provider: "salesforce",
		Action:   models.ActionCreate,
		Payload:  map[string]interface{}{"name": "Alice"},
	})
	if err == nil {
		t.Fatal("expected retry exhaustion error")
	}
	if !strings.Contains(err.Error(), "retry attempts exhausted") {
		t.Fatalf("expected retry exhaustion message, got %v", err)
	}
}

func TestHandleNonRetryableFailsFast(t *testing.T) {
	adapter := &stubAdapter{
		provider:        "salesforce",
		transformResult: map[string]interface{}{"sf_name": "Alice"},
		createErr:       errors.New("permanent provider error"),
	}
	p := newTestProcessor(adapter)

	err := p.Handle(context.Background(), &models.SyncEvent{
		RecordID: "r7",
		Provider: "salesforce",
		Action:   models.ActionCreate,
		Payload:  map[string]interface{}{"name": "Alice"},
	})
	if err == nil {
		t.Fatal("expected non-retryable error")
	}
	if !strings.Contains(err.Error(), "non-retryable") {
		t.Fatalf("expected non-retryable failure message, got %v", err)
	}
	if adapter.createCalls != 1 {
		t.Fatalf("expected fail-fast single attempt, got %d", adapter.createCalls)
	}
}
