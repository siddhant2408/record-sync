package crm

import "context"

// Adapter defines provider-facing CRUD operations and payload transformation.
type Adapter interface {
	Provider() string
	Transform(basePayload map[string]interface{}) (map[string]interface{}, error)
	Create(ctx context.Context, recordID string, providerPayload map[string]interface{}) error
	Update(ctx context.Context, recordID string, providerPayload map[string]interface{}) error
	Delete(ctx context.Context, recordID string) error
}
