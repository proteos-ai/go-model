package accountmodel

import (
	"go.proteos.ai/model/common"
	"time"
)

// OrganizationKind says what an organization is for. A production org is a
// customer's org. A staging org and a sandbox org belong to one production
// org, their parent, and are places to deploy to before production.
type OrganizationKind string

const (
	OrganizationKindProduction OrganizationKind = "production"
	OrganizationKindStaging    OrganizationKind = "staging"
	OrganizationKindSandbox    OrganizationKind = "sandbox"
)

type Organization struct {
	Id          string           `json:"id" sortable:""`
	Name        string           `json:"name" sortable:""`
	Description string           `json:"description" sortable:""`
	Kind        OrganizationKind `json:"kind" sortable:""`
	// ParentOrgId is the production org a staging or sandbox org belongs to;
	// empty for a production org.
	ParentOrgId string         `json:"parent_org_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at" sortable:""`
	CreatedBy   common.UserRef `json:"created_by" sortable:""`
	UpdatedAt   time.Time      `json:"updated_at" sortable:""`
	UpdatedBy   common.UserRef `json:"updated_by" sortable:""`
}
