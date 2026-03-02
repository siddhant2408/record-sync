package crm

import (
	"context"
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// DefaultAdapter is the default provider adapter implementation used by this exercise.
// It applies a static field mapping and stores records in memory to mimic external CRM behavior.
type DefaultAdapter struct {
	provider     string
	logger       *zap.Logger
	fieldMapping map[string]string

	mu      sync.RWMutex
	records map[string]map[string]interface{}
}

// NewDefaultAdapter constructs an adapter for one provider with base->provider field mapping.
func NewDefaultAdapter(provider string, logger *zap.Logger, fieldMapping map[string]string) *DefaultAdapter {
	return &DefaultAdapter{
		provider:     provider,
		logger:       logger,
		fieldMapping: fieldMapping,
		records:      make(map[string]map[string]interface{}),
	}
}

// Provider returns the provider key handled by this adapter.
func (a *DefaultAdapter) Provider() string {
	return a.provider
}

// Transform converts a base payload into provider schema using configured field mapping.
func (a *DefaultAdapter) Transform(basePayload map[string]interface{}) (map[string]interface{}, error) {
	if basePayload == nil {
		return nil, fmt.Errorf("payload is required")
	}

	transformed := make(map[string]interface{}, len(a.fieldMapping))
	for sourceField, destinationField := range a.fieldMapping {
		value, ok := basePayload[sourceField]
		if !ok {
			return nil, fmt.Errorf("missing field %s", sourceField)
		}
		transformed[destinationField] = value
	}

	return transformed, nil
}

// Create inserts a new provider record in the in-memory provider store.
func (a *DefaultAdapter) Create(ctx context.Context, recordID string, providerPayload map[string]interface{}) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.records[recordID]; exists {
		return fmt.Errorf("provider record already exists: %s", recordID)
	}
	a.records[recordID] = cloneMap(providerPayload)
	a.logger.Info(
		"crm create",
		zap.String("provider", a.provider),
		zap.String("record_id", recordID),
		zap.Any("payload", providerPayload),
		zap.Any("records", a.records),
	)
	return nil
}

// Update replaces an existing provider record in the in-memory provider store.
func (a *DefaultAdapter) Update(ctx context.Context, recordID string, providerPayload map[string]interface{}) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.records[recordID]; !exists {
		return fmt.Errorf("provider record not found: %s", recordID)
	}
	a.records[recordID] = cloneMap(providerPayload)
	a.logger.Info(
		"crm update",
		zap.String("provider", a.provider),
		zap.String("record_id", recordID),
		zap.Any("payload", providerPayload),
		zap.Any("records", a.records),
	)
	return nil
}

// Delete removes a provider record from the in-memory provider store.
func (a *DefaultAdapter) Delete(ctx context.Context, recordID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.records, recordID)
	a.logger.Info(
		"crm delete",
		zap.String("provider", a.provider),
		zap.String("record_id", recordID),
		zap.Any("records", a.records),
	)
	return nil
}

func cloneMap(payload map[string]interface{}) map[string]interface{} {
	if payload == nil {
		return nil
	}
	cloned := make(map[string]interface{}, len(payload))
	for key, value := range payload {
		cloned[key] = value
	}
	return cloned
}
