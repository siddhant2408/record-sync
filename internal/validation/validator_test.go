package validation

import (
	"testing"

	"record-sync/internal/models"
)

func TestValidate(t *testing.T) {
	validator := NewEventValidator()
	err := validator.Validate(&models.SyncEvent{
		RecordID: "1",
		Provider: "salesforce",
		Action:   models.ActionCreate,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidateMissingAction(t *testing.T) {
	validator := NewEventValidator()
	err := validator.Validate(&models.SyncEvent{
		RecordID: "1",
		Provider: "salesforce",
	})
	if err == nil {
		t.Fatal("expected missing action error")
	}
}

func TestValidateInvalidAction(t *testing.T) {
	validator := NewEventValidator()
	err := validator.Validate(&models.SyncEvent{
		RecordID: "1",
		Provider: "salesforce",
		Action:   models.Action("invalid"),
	})
	if err == nil {
		t.Fatal("expected invalid action error")
	}
}
