package connectormodel

import (
	"time"
)

// ConnectorMappingFailure is one event a connector mapping could not apply.
// It backs the failures list and the retry action, so a failed event is
// visible without reading the dead-letter stream. It holds no payload: a
// retry reads the source object again by its id. An event that fails again
// updates its row (unique per mapping, direction and event id).
type ConnectorMappingFailure struct {
	Id                  string `json:"id"`
	OrgId               string `json:"org_id"`
	ConnectorMappingKey string `json:"connector_mapping_key"`
	// Direction is inbound or outbound, never bidirectional.
	Direction ConnectorMappingDirection `json:"direction"`
	EventId   string                    `json:"event_id"`
	// Verb, ConnectionId and the source's id name what a retry reads again:
	// RemoteId for an inbound failure, RecordId for an outbound one. The
	// other id is set when the pair was linked.
	Verb         RemoteEntityVerb `json:"verb"`
	ConnectionId string           `json:"connection_id"`
	RemoteId     string           `json:"remote_id,omitempty"`
	RecordId     string           `json:"record_id,omitempty"`

	ErrorCode    string `json:"error_code"`
	ErrorMessage string `json:"error_message"`
	// Attempts counts how often the event failed.
	Attempts   int        `json:"attempts"`
	IsResolved bool       `json:"is_resolved"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at" sortable:""`
	UpdatedAt  time.Time  `json:"updated_at" sortable:""`
}
