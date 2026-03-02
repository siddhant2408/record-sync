package processor

import (
	"context"
	"fmt"

	"record-sync/internal/crm"
	"record-sync/internal/models"
	"record-sync/internal/ratelimit"
	"record-sync/internal/retry"
	"record-sync/internal/validation"
)

// Handler defines event processing behavior used by worker pool.
type Handler interface {
	Handle(ctx context.Context, event *models.SyncEvent) error
}

// Processor validates and executes one sync event.
type Processor struct {
	adapters  map[string]crm.Adapter
	limiters  map[string]*ratelimit.Limiter
	retrier   *retry.Executor
	validator validation.Validator
}

// New creates an event processor with provider dependencies.
func New(
	adapters map[string]crm.Adapter,
	limiters map[string]*ratelimit.Limiter,
	retrier *retry.Executor,
	validator validation.Validator,
) *Processor {
	return &Processor{
		adapters:  adapters,
		limiters:  limiters,
		retrier:   retrier,
		validator: validator,
	}
}

// Handle validates, transforms, and executes provider CRUD for one event.
func (p *Processor) Handle(ctx context.Context, event *models.SyncEvent) error {
	if err := p.validator.Validate(event); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	adapter, ok := p.adapters[event.Provider]
	if !ok {
		return fmt.Errorf("provider adapter not configured: %s", event.Provider)
	}

	limiter, ok := p.limiters[event.Provider]
	if !ok {
		return fmt.Errorf("provider limiter not configured: %s", event.Provider)
	}

	var providerPayload map[string]interface{}
	if event.Action != models.ActionDelete {
		payload, err := adapter.Transform(event.Payload)
		if err != nil {
			return fmt.Errorf("payload transform failed: %w", err)
		}
		providerPayload = payload
	}

	err := p.retrier.Execute(ctx, func() error {
		return p.executeAttempt(ctx, adapter, limiter, event, providerPayload)
	})
	if err != nil {
		return fmt.Errorf("provider sync failed: %w", err)
	}

	return nil
}

func (p *Processor) executeAttempt(
	ctx context.Context,
	adapter crm.Adapter,
	limiter *ratelimit.Limiter,
	event *models.SyncEvent,
	providerPayload map[string]interface{},
) error {
	if err := limiter.Wait(ctx); err != nil {
		return fmt.Errorf("provider rate limit wait failed: %w", err)
	}

	switch event.Action {
	case models.ActionCreate:
		if err := adapter.Create(ctx, event.RecordID, providerPayload); err != nil {
			return fmt.Errorf("provider create failed: %w", err)
		}
	case models.ActionUpdate:
		if err := adapter.Update(ctx, event.RecordID, providerPayload); err != nil {
			return fmt.Errorf("provider update failed: %w", err)
		}
	case models.ActionDelete:
		if err := adapter.Delete(ctx, event.RecordID); err != nil {
			return fmt.Errorf("provider delete failed: %w", err)
		}
	}
	return nil
}
