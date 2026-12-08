package connectormodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// ConnectorMappingResync is the outbound resync of one connector mapping:
// every record of the mapping's entity is applied to the connected system
// again, as it is now. A mapping has at most one; asking again starts it
// over. The inbound resync has no row here: the connector keeps its own
// position (kit.ConnectorWithResync).
type ConnectorMappingResync struct {
	OrgId               string `json:"org_id"`
	ConnectorMappingKey string `json:"connector_mapping_key"`
	// Cursor is the id of the last record applied; the walk goes by id.
	Cursor string `json:"-"`
	// RecordCount counts the records the walk has read so far.
	RecordCount int            `json:"record_count"`
	RequestedBy common.UserRef `json:"requested_by"`
	RequestedAt time.Time      `json:"requested_at"`
	// FinishedAt is set once the walk reached the last record.
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
