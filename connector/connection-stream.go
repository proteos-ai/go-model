package connectormodel

import "time"

// ConnectionStream is the state of one supervised connector stream
// (kit.ConnectorWithStreams): where it resumes and how it last fared. A
// per-connection stream has one per connection; a per-app stream one per
// connector, with an empty ConnectionId.
type ConnectionStream struct {
	ConnectorKey string `json:"connector_key"`
	StreamKey    string `json:"stream_key"`
	ConnectionId string `json:"connection_id,omitempty"`
	// Checkpoint is the stream's opaque resume position ("" before the
	// first commit) and CommittedAt when it was stored.
	Checkpoint  string     `json:"-"`
	CommittedAt *time.Time `json:"committed_at,omitempty"`
	// Health is the last state reported (live, degraded, failing) with its
	// detail, and HealthAt when it was reported.
	Health       string     `json:"health"`
	HealthDetail string     `json:"health_detail,omitempty"`
	HealthAt     *time.Time `json:"health_at,omitempty"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
