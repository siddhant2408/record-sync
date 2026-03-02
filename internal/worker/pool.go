package worker

import (
	"context"

	"go.uber.org/zap"
	"record-sync/internal/dispatcher"
	"record-sync/internal/processor"
)

// Pool executes sync events pulled from dispatcher using an injected processor.
type Pool struct {
	dispatcher *dispatcher.Dispatcher
	processor  processor.Handler
	logger     *zap.Logger
	workers    int
}

// New constructs a worker pool with injected dependencies.
func New(
	dispatcher *dispatcher.Dispatcher,
	processor processor.Handler,
	logger *zap.Logger,
	workers int,
) *Pool {
	return &Pool{
		dispatcher: dispatcher,
		processor:  processor,
		logger:     logger,
		workers:    workers,
	}
}

// Start launches configured worker goroutines.
func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		go p.worker(ctx)
	}
}

func (p *Pool) worker(ctx context.Context) {
	for {
		select {
		case event := <-p.dispatcher.WorkChannel():
			if err := p.processor.Handle(ctx, event); err != nil {
				p.logger.Error("event processing failed", zap.Error(err))
			}
			p.dispatcher.Done(event.RecordID)
		case <-ctx.Done():
			return
		}
	}
}
