package container

import (
	"context"
	"fmt"
	"time"

	"record-sync/internal/crm"
	"record-sync/internal/dispatcher"
	"record-sync/internal/ingress"
	"record-sync/internal/processor"
	"record-sync/internal/ratelimit"
	"record-sync/internal/repository"
	"record-sync/internal/retry"
	"record-sync/internal/validation"
	"record-sync/internal/worker"

	"go.uber.org/zap"
)

// Container wires all runtime dependencies for the sync service.
type Container struct {
	Logger     *zap.Logger
	Dispatcher *dispatcher.Dispatcher
	Processor  *processor.Processor
	Ingress    *ingress.HTTPServer
	Pool       *worker.Pool
	Adapters   map[string]crm.Adapter
	Limiters   map[string]*ratelimit.Limiter
}

// New builds the default application graph for local execution.
func New() (*Container, error) {
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}

	dispatcher := dispatcher.New(1000)
	validator := validation.NewEventValidator()
	retrier := retry.NewExecutor(4, 200*time.Millisecond, 2*time.Second, 0.2, crm.IsRetryable)

	limitFetcher := repository.NewStaticLimitFetcher(map[string]int{
		"salesforce": 10,
		"hubspot":    12,
	}, 10)
	limitRepo := repository.NewLimitRepository(limitFetcher)

	adapters, limiters, err := buildProviders(context.Background(), logger, limitRepo)
	if err != nil {
		return nil, err
	}

	proc := processor.New(adapters, limiters, retrier, validator)
	ingressServer := ingress.NewHTTPServer(dispatcher, logger)
	pool := worker.New(dispatcher, proc, logger, 8)

	return &Container{
		Logger:     logger,
		Dispatcher: dispatcher,
		Processor:  proc,
		Ingress:    ingressServer,
		Pool:       pool,
		Adapters:   adapters,
		Limiters:   limiters,
	}, nil
}

// buildProviders creates one adapter and one limiter per provider.
func buildProviders(ctx context.Context, logger *zap.Logger, repo *repository.LimitRepository) (map[string]crm.Adapter, map[string]*ratelimit.Limiter, error) {
	type providerConfig struct {
		name    string
		mapping map[string]string
	}

	providers := []providerConfig{
		{name: "salesforce", mapping: map[string]string{"name": "sf_name", "email": "sf_email"}},
		{name: "hubspot", mapping: map[string]string{"name": "hs_name", "email": "hs_email"}},
	}

	adapters := make(map[string]crm.Adapter, len(providers))
	limiters := make(map[string]*ratelimit.Limiter, len(providers))

	for _, provider := range providers {
		limit, err := repo.GetLimit(ctx, provider.name)
		if err != nil {
			return nil, nil, fmt.Errorf("fetch limit for provider %s: %w", provider.name, err)
		}
		limiters[provider.name] = ratelimit.New(limit)
		adapters[provider.name] = crm.NewDefaultAdapter(provider.name, logger, provider.mapping)
	}

	return adapters, limiters, nil
}
