package metaapi

import (
	"go.proteos.ai/model/common"
	"go.proteos.ai/model/meta"
)

type CreateCustomDomainRequest struct {
	// Hostname is normalized by the service (lowercase, ASCII/punycode, no
	// trailing dot); see logic.NormalizeHostname for what is rejected.
	Hostname string `json:"hostname" validate:"required"`
	// RootPageSlug optionally names the org's public page served at "/".
	RootPageSlug string `json:"root_page_slug"`
}

// UpdateCustomDomainRequest is a partial update. The hostname is the row's
// key and not updatable (delete and recreate). An empty root_page_slug
// clears the root page.
type UpdateCustomDomainRequest struct {
	RootPageSlug *string `json:"root_page_slug,omitempty"`
}

type GetManyCustomDomainsQuery struct {
	Hostname     *string `json:"hostname" db:"hostname"`
	Status       *string `json:"status" db:"status"`
	RootPageSlug *string `json:"root_page_slug" db:"root_page_slug"`
	CreatedBy    *string `json:"created_by" db:"created_by->>'id'"`
	UpdatedBy    *string `json:"updated_by" db:"updated_by->>'id'"`
	common.Pagination
	common.Sorting
}

type GetManyCustomDomainsResponse struct {
	Meta common.ResponseMeta      `json:"meta"`
	Data []metamodel.CustomDomain `json:"data"`
}

// PublicCustomDomainResponse is the payload of the unauthenticated
// GET /meta/v1/public/custom-domains/{hostname}: just what the SPA needs to
// render the org's public pages under that host. Only ACTIVE domains resolve;
// pending, failed and unknown hostnames 404 identically. Deliberately not the
// full CustomDomain: no records, checks or audit fields ride on an
// unauthenticated response.
type PublicCustomDomainResponse struct {
	OrgId        string `json:"org_id"`
	Hostname     string `json:"hostname"`
	RootPageSlug string `json:"root_page_slug,omitempty"`
}
