package dispatcher

import (
	"record-sync/internal/models"
	"testing"
)

func TestCoalescing(t *testing.T) {
	d := New(10)

	e1 := &models.SyncEvent{RecordID: "1", Version: 1}
	e2 := &models.SyncEvent{RecordID: "1", Version: 2}

	d.Submit(e1)
	d.Submit(e2)

	event := <-d.WorkChannel()

	if event.Version != 1 {
		t.Fatalf("expected first version 1, got %d", event.Version)
	}

	d.Done("1")

	next := <-d.WorkChannel()

	if next.Version != 2 {
		t.Fatalf("expected coalesced version 2, got %d", next.Version)
	}
}
