package connectormodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// ConnectorMappingExtension contributes attribute mappings to ONE connector
// mapping without owning it, the way an EntityExtension contributes
// attributes to an entity. It has no status: its fields sync whenever its
// host is active. The row stores the author's fields UNSTAMPED; the stamp is
// derived when the host's merged list is written. ConnectorMappingKey is
// fixed after create.
type ConnectorMappingExtension struct {
	Key                 string `json:"key" sortable:""`
	OrgId               string `json:"org_id"`
	Title               string `json:"title" sortable:""`
	Description         string `json:"description"`
	ModuleSlug          string `json:"module_slug" sortable:""`
	ConnectorMappingKey string `json:"connector_mapping_key" sortable:""`
	// AttributeMappings are the contributed attribute mappings exactly as authored.
	AttributeMappings []ConnectorAttributeMapping `json:"attribute_mappings"`
	CreatedAt         time.Time                   `json:"created_at" sortable:""`
	CreatedBy         common.UserRef              `json:"created_by"`
	UpdatedAt         time.Time                   `json:"updated_at" sortable:""`
	UpdatedBy         common.UserRef              `json:"updated_by"`
}
