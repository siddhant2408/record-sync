package models

// Action describes supported outbound synchronization operations.
type Action string

const (
	ActionCreate Action = "create"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
)

// SyncEvent is the normalized record-level work item consumed by workers.
type SyncEvent struct {
	RecordID string
	Version  int64
	Provider string
	Action   Action
	Payload  map[string]interface{}
}
