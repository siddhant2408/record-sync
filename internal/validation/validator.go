package validation

import (
	"fmt"

	"record-sync/internal/models"
)

// Validator validates required event fields and action allow-list.
type Validator interface {
	Validate(event *models.SyncEvent) error
}

// EventValidator is the default validator for sync events.
type EventValidator struct{}

// NewEventValidator builds the default event validator.
func NewEventValidator() *EventValidator {
	return &EventValidator{}
}

// Validate enforces required event metadata and accepted CRUD actions.
func (v *EventValidator) Validate(event *models.SyncEvent) error {
	if event == nil {
		return fmt.Errorf("event is required")
	}
	if event.RecordID == "" {
		return fmt.Errorf("record id is required")
	}
	if event.Provider == "" {
		return fmt.Errorf("provider is required")
	}
	if event.Action == "" {
		return fmt.Errorf("action is required")
	}

	switch event.Action {
	case models.ActionCreate, models.ActionUpdate, models.ActionDelete:
		return nil
	default:
		return fmt.Errorf("unsupported action: %s", event.Action)
	}
}
