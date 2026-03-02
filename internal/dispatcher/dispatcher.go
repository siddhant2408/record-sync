package dispatcher

import (
	"record-sync/internal/models"
	"sync"
)

type recordState struct {
	busy    bool
	pending *models.SyncEvent
}

// Dispatcher enforces per-record serialization with one pending slot for coalescing.
type Dispatcher struct {
	mu      sync.Mutex
	records map[string]*recordState
	workCh  chan *models.SyncEvent
}

// New constructs a dispatcher with buffered work channel.
func New(buffer int) *Dispatcher {
	return &Dispatcher{
		records: make(map[string]*recordState),
		workCh:  make(chan *models.SyncEvent, buffer),
	}
}

// Submit enqueues work for a record.
// If the record is already in-flight, the newest event replaces pending.
func (d *Dispatcher) Submit(event *models.SyncEvent) {
	d.mu.Lock()
	defer d.mu.Unlock()

	state, ok := d.records[event.RecordID]
	if !ok {
		state = &recordState{}
		d.records[event.RecordID] = state
	}

	if state.busy {
		state.pending = event
		return
	}

	state.busy = true
	d.workCh <- event
}

// WorkChannel returns the stream consumed by workers.
func (d *Dispatcher) WorkChannel() <-chan *models.SyncEvent {
	return d.workCh
}

// Done marks completion for one record and promotes pending event if present.
func (d *Dispatcher) Done(recordID string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	state := d.records[recordID]
	if state == nil {
		return
	}

	if state.pending != nil {
		next := state.pending
		state.pending = nil
		d.workCh <- next
		return
	}

	delete(d.records, recordID)
}
