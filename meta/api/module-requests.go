package metaapi

import (
	"go.proteos.ai/model/common"
	"go.proteos.ai/model/meta"
)

type DeployModuleRequest struct {
	Slug        string `json:"slug" validate:"required"`
	Version     string `json:"version" validate:"required"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// ManagedBy stamps the module org | platform (module.json "managed_by").
	// Empty keeps the stored value (org on create). Only a platform admin may
	// set or clear platform.
	ManagedBy common.ManagedBy `json:"managed_by,omitempty" form:"managed_by"`
	// Listing and Release name the registry release this deploy installs
	// (`proteos/tasks`, `0.3.1`). Both or neither; empty means a deploy from a
	// local folder. Every deploy writes them, so an empty pair clears a
	// previous install's: the row always says what was deployed last.
	Listing string `json:"listing" form:"listing"`
	Release string `json:"release" form:"release"`
}

type UpdateModuleRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type GetManyModulesQuery struct {
	Slug          *string                 `json:"slug" db:"slug"`
	Name          *string                 `json:"name" db:"name"`
	IsDeactivated *bool                   `json:"is_deactivated" db:"is_deactivated"`
	FileId        *string                 `json:"file_id" db:"file_id"`
	Status        *metamodel.ModuleStatus `json:"status" db:"status"`
	Version       *string                 `json:"version" db:"version"`
	ManagedBy     *string                 `json:"managed_by" db:"managed_by"`
	Listing       *string                 `json:"listing" db:"listing"`
	CreatedBy     *string                 `json:"created_by" db:"created_by->>'id'"`
	UpdatedBy     *string                 `json:"updated_by" db:"updated_by->>'id'"`
	common.Pagination
	common.Sorting
}

type GetManyModulesResponse struct {
	Meta common.ResponseMeta `json:"meta"`
	Data []metamodel.Module  `json:"data"`
}
