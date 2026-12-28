package metaapi

import (
	"go.proteos.ai/model/common"
	"go.proteos.ai/model/meta"
)

type CreateCustomDomainRequest struct {
	// Hostname is normalized by the service (lowercase, ASCII/punycode, no
	// trailing dot); see logic.NormalizeHostname for what is rejected.
	Hostname string `json:"hostname" validate:"required"`
	// SiteSlug optionally names the org's site the hostname serves.
	SiteSlug string `json:"site_slug"`
}

// UpdateCustomDomainRequest is a partial update. The hostname is the row's
// key and not updatable (delete and recreate). An empty site_slug takes
// the site off the hostname.
type UpdateCustomDomainRequest struct {
	SiteSlug *string `json:"site_slug,omitempty"`
}

type GetManyCustomDomainsQuery struct {
	Hostname  *string `json:"hostname" db:"hostname"`
	Status    *string `json:"status" db:"status"`
	SiteSlug  *string `json:"site_slug" db:"site_slug"`
	CreatedBy *string `json:"created_by" db:"created_by->>'id'"`
	UpdatedBy *string `json:"updated_by" db:"updated_by->>'id'"`
	common.Pagination
	common.Sorting
}

type GetManyCustomDomainsResponse struct {
	Meta common.ResponseMeta      `json:"meta"`
	Data []metamodel.CustomDomain `json:"data"`
}

// PublicCustomDomainResponse is the payload of the unauthenticated
// GET /meta/v1/public/custom-domains/{hostname}: just what serving the
// hostname needs. Only ACTIVE domains resolve; pending, failed and unknown
// hostnames 404 identically. Deliberately not the full CustomDomain: no
// records, checks or audit fields ride on an unauthenticated response.
type PublicCustomDomainResponse struct {
	OrgId    string `json:"org_id"`
	Hostname string `json:"hostname"`
	// Site is the site the hostname serves; absent while it has none.
	Site *PublicSite `json:"site,omitempty"`
	// RootPageSlug is the page of the site's "/" route. Deprecated: read
	// Site. Kept for web app bundles and site-service builds from before
	// there were sites, which a visitor or a rollout may still be running.
	RootPageSlug string `json:"root_page_slug,omitempty"`
}
