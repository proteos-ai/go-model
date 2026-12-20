package metamodel

import (
	"go.proteos.ai/model/common"
	"time"
)

type Module struct {
	Slug          string `json:"slug" sortable:""`
	OrgId         string `json:"org_id" sortable:""`
	Name          string `json:"name" sortable:""`
	Description   string `json:"description" sortable:""`
	FileId        string `json:"file_id" sortable:""`
	Version       string `json:"version" sortable:""`
	IsDeactivated bool   `json:"is_deactivated" sortable:""`
	Status        string `json:"status" sortable:""`
	// ManagedBy is who controls the module. Only a platform admin may
	// redeploy, deactivate or delete a platform-managed module.
	ManagedBy     common.ManagedBy `json:"managed_by" sortable:""`
	StatusDetails string           `json:"status_details" sortable:""`
	// Listing and Release name the registry release installed in this org
	// (`proteos/tasks`, `0.3.1`); empty for a module deployed from a folder.
	Listing string `json:"listing" sortable:""`
	Release string `json:"release" sortable:""`
	// The Source fields say which Git commit the module was last deployed
	// from; all empty for a deploy from a folder that is not in Git, as a
	// registry install is. SourceRemote is the repository's address without
	// credentials (empty for a checkout with no remote another machine can
	// reach), SourceCommit the full commit id, and SourcePath the module's
	// folder inside the repository (empty for its top folder). SourceIsDirty
	// means the folder held changes that were not committed, so the deployed
	// module may differ from the commit. See ValidateModuleSource.
	SourceRemote  string         `json:"source_remote" sortable:""`
	SourceCommit  string         `json:"source_commit" sortable:""`
	SourcePath    string         `json:"source_path" sortable:""`
	SourceIsDirty bool           `json:"source_is_dirty" sortable:""`
	CreatedAt     time.Time      `json:"created_at" sortable:""`
	CreatedBy     common.UserRef `json:"created_by" sortable:""`
	UpdatedAt     time.Time      `json:"updated_at" sortable:""`
	UpdatedBy     common.UserRef `json:"updated_by" sortable:""`
}
