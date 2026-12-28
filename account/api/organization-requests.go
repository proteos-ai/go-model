package accountapi

import (
	"go.proteos.ai/model/account"
	"go.proteos.ai/model/common"
)

type CreateOrganizationRequest struct {
	Name        string `json:"name" form:"name" validate:"required"`
	Description string `json:"description" form:"description"`
	// Kind defaults to production. A staging or sandbox org needs ParentOrgId.
	Kind accountmodel.OrganizationKind `json:"kind,omitempty" form:"kind,omitempty" validate:"omitempty,oneof=production staging sandbox"`
	// ParentOrgId is the production org a staging or sandbox org belongs to.
	ParentOrgId string `json:"parent_org_id,omitempty" form:"parent_org_id,omitempty"`
}

type UpdateOrganizationRequest struct {
	Name        *string `json:"name,omitempty" form:"name,omitempty"`
	Description *string `json:"description,omitempty" form:"description,omitempty"`
}

type GetManyOrganizationsQuery struct {
	Id          string `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
	Kind        string `json:"kind" db:"kind"`
	ParentOrgId string `json:"parent_org_id" db:"parent_org_id"`
	CreatedBy   string `json:"created_by" db:"created_by->>'id'"`
	UpdatedBy   string `json:"updated_by" db:"updated_by->>'id'"`
	common.Pagination
	common.Sorting
}

// DeleteOrganizationQuery is what a delete may ask for. SkipWait deletes a
// production org's data at once instead of after its wait, and ends the wait
// of one that is already waiting; platform admins only.
type DeleteOrganizationQuery struct {
	SkipWait bool `json:"skip_wait"`
}

type GetManyOrganizationsResponse struct {
	Meta common.ResponseMeta         `json:"meta"`
	Data []accountmodel.Organization `json:"data"`
}
