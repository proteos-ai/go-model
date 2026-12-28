package metaapi

import (
	"time"

	"go.proteos.ai/model/common"
	"go.proteos.ai/model/meta"
)

type CreateSiteRequest struct {
	Slug                    string                   `json:"slug" validate:"required"`
	Name                    string                   `json:"name" validate:"required"`
	Routes                  []metamodel.SiteRoute    `json:"routes"`
	IsEveryPublicPageRouted bool                     `json:"is_every_public_page_routed"`
	HeaderPageSlug          string                   `json:"header_page_slug"`
	FooterPageSlug          string                   `json:"footer_page_slug"`
	NotFoundPageSlug        string                   `json:"not_found_page_slug"`
	Redirects               []metamodel.SiteRedirect `json:"redirects"`
	Head                    metamodel.SiteHead       `json:"head"`
	// PublishMode defaults to manual.
	PublishMode metamodel.SitePublishMode `json:"publish_mode"`
}

// UpdateSiteRequest is a partial update: an absent field keeps its value, a
// present one replaces it whole (the routes, not one route). The slug is the
// site's key and not updatable.
type UpdateSiteRequest struct {
	Name                    *string                    `json:"name,omitempty"`
	Routes                  *[]metamodel.SiteRoute     `json:"routes,omitempty"`
	IsEveryPublicPageRouted *bool                      `json:"is_every_public_page_routed,omitempty"`
	HeaderPageSlug          *string                    `json:"header_page_slug,omitempty"`
	FooterPageSlug          *string                    `json:"footer_page_slug,omitempty"`
	NotFoundPageSlug        *string                    `json:"not_found_page_slug,omitempty"`
	Redirects               *[]metamodel.SiteRedirect  `json:"redirects,omitempty"`
	Head                    *metamodel.SiteHead        `json:"head,omitempty"`
	PublishMode             *metamodel.SitePublishMode `json:"publish_mode,omitempty"`
}

type GetManySitesQuery struct {
	Slug        *string `json:"slug" db:"slug"`
	Name        *string `json:"name" db:"name"`
	PublishMode *string `json:"publish_mode" db:"publish_mode"`
	CreatedBy   *string `json:"created_by" db:"created_by->>'id'"`
	UpdatedBy   *string `json:"updated_by" db:"updated_by->>'id'"`
	common.Pagination
	common.Sorting
}

type GetManySitesResponse struct {
	Meta common.ResponseMeta `json:"meta"`
	Data []metamodel.Site    `json:"data"`
}

// PublicSite is a site as the unauthenticated routes answer it: what it
// serves where, which a visitor could learn by visiting, and nothing about
// who made it. site-service publishes from it; the web app routes by it on
// a domain whose site has no release yet.
type PublicSite struct {
	Slug string `json:"slug"`
	// Hostname is where the site answers without a custom domain; empty
	// where the platform has no sites domain.
	Hostname string `json:"hostname,omitempty"`
	// LivePages says where the site's live release serves each of its pages:
	// page slug to path. What visitors get, which trails what is saved while
	// a build runs or a draft waits. Empty for a site never published.
	LivePages               map[string]string         `json:"live_pages,omitempty"`
	Routes                  []metamodel.SiteRoute     `json:"routes"`
	IsEveryPublicPageRouted bool                      `json:"is_every_public_page_routed"`
	HeaderPageSlug          string                    `json:"header_page_slug,omitempty"`
	FooterPageSlug          string                    `json:"footer_page_slug,omitempty"`
	NotFoundPageSlug        string                    `json:"not_found_page_slug,omitempty"`
	Redirects               []metamodel.SiteRedirect  `json:"redirects"`
	Head                    metamodel.SiteHead        `json:"head"`
	PublishMode             metamodel.SitePublishMode `json:"publish_mode"`
	UpdatedAt               time.Time                 `json:"updated_at"`
}

// PublicSiteListResponse is the payload of the unauthenticated
// GET /meta/v1/public/orgs/{orgId}/sites: every site of the org.
type PublicSiteListResponse struct {
	Sites []PublicSite `json:"sites"`
}
