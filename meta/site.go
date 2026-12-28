package metamodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// Site is what a hostname serves: which public page answers at which
// path, the page drawn above and below every one of them, where old
// addresses lead, and what the document head says.
//
// A site belongs to an org and is keyed by (org_id, slug). It answers at its
// own hostname on the platform's sites domain, and at every custom domain
// that names it (CustomDomain.SiteSlug); several domains may name the same
// one. Publishing renders a site's routes to HTML (site-service), so a site
// is the unit that is published, previewed and rolled back.
type Site struct {
	Slug  string `json:"slug" sortable:""`
	OrgId string `json:"org_id" sortable:""`
	Name  string `json:"name" sortable:""`
	// Subdomain is the label the site answers under on the platform's sites
	// domain: its slug and a short code of its org, so it is one site's
	// across every org. Made with the site and never changed.
	Subdomain string `json:"-"`
	// Hostname is where the site answers without a custom domain:
	// <subdomain>.<sites domain>. Read-only; empty where the platform has no
	// sites domain.
	Hostname string `json:"hostname,omitempty" bun:"-"`
	// Routes says which public page answers at which path. A path is listed
	// once; a page may be listed at several.
	Routes []SiteRoute `json:"routes"`
	// IsEveryPublicPageRouted additionally serves every public page of the
	// org at /<slug>, unless a route already holds that path. It is how a
	// custom domain behaved before there were sites, and what the sites made
	// for those domains keep; a site made afterwards lists its routes.
	IsEveryPublicPageRouted bool `json:"is_every_public_page_routed" sortable:""`
	// HeaderPageSlug / FooterPageSlug name public pages drawn above and
	// below every route. Empty: none.
	HeaderPageSlug string `json:"header_page_slug,omitempty" sortable:""`
	FooterPageSlug string `json:"footer_page_slug,omitempty" sortable:""`
	// NotFoundPageSlug names the public page answered, with status 404, at a
	// path the site does not serve. Empty: a plain note.
	NotFoundPageSlug string          `json:"not_found_page_slug,omitempty" sortable:""`
	Redirects        []SiteRedirect  `json:"redirects"`
	Head             SiteHead        `json:"head"`
	PublishMode      SitePublishMode `json:"publish_mode" sortable:""`
	// PublishStatus is how the site's last build went, as site-service
	// reported it. Read-only: absent until the site was built once.
	PublishStatus *SitePublishStatus `json:"publish_status,omitempty"`
	CreatedAt     time.Time          `json:"created_at" sortable:""`
	CreatedBy     common.UserRef     `json:"created_by" sortable:""`
	UpdatedAt     time.Time          `json:"updated_at" sortable:""`
	UpdatedBy     common.UserRef     `json:"updated_by" sortable:""`
}

// SiteRoute serves a public page at a path of the site. "/" is the root.
type SiteRoute struct {
	Path     string `json:"path"`
	PageSlug string `json:"page_slug"`
}

// SiteRedirect answers From with a permanent redirect to To: a path of the
// site, or an absolute https URL.
type SiteRedirect struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// SiteHead is what a page of the site says in its document head when the
// page itself does not (Page.Description, Page.SocialImageUrl).
type SiteHead struct {
	// TitleSuffix follows every page's name in the title: "Pricing · Acme".
	TitleSuffix    string `json:"title_suffix,omitempty"`
	Description    string `json:"description,omitempty"`
	SocialImageUrl string `json:"social_image_url,omitempty"`
	// FaviconUrl is the icon a browser tab shows for every page of the site.
	FaviconUrl string `json:"favicon_url,omitempty"`
}

// SitePublishMode says when a change to the site or its pages goes live.
type SitePublishMode string

const (
	// SitePublishModeOnSave publishes every change as it is saved.
	SitePublishModeOnSave SitePublishMode = "on_save"
	// SitePublishModeManual builds a draft from every change, which goes
	// live when its author publishes it.
	SitePublishModeManual SitePublishMode = "manual"
)

// SitePublishState says where the site's latest build stands.
type SitePublishState string

const (
	// SitePublishStatePublished: the latest build is live.
	SitePublishStatePublished SitePublishState = "published"
	// SitePublishStateDraft: the latest build waits to be published.
	SitePublishStateDraft SitePublishState = "draft"
	// SitePublishStateFailed: the last build failed. What is live, and the
	// draft before it, are as they were.
	SitePublishStateFailed SitePublishState = "failed"
)

// SitePublishStatus is how a site's last build went.
type SitePublishStatus struct {
	State SitePublishState `json:"state"`
	At    time.Time        `json:"at"`
	// ReleaseId is the latest release built: the live one when published,
	// the draft when draft, the last good one when failed.
	ReleaseId string `json:"release_id,omitempty"`
	// LiveReleaseId is the release visitors get. Empty before the first
	// publish.
	LiveReleaseId string `json:"live_release_id,omitempty"`
	// LivePages says where the live release serves each of its pages: page
	// slug to path. It is of the live release whatever the state, so it is
	// what visitors get and not what is saved. Empty before the first
	// publish.
	LivePages map[string]string `json:"live_pages,omitempty"`
	// PreviewUrl shows ReleaseId without making it live. Empty where
	// previews are not set up.
	PreviewUrl string `json:"preview_url,omitempty"`
	// Errors are why a build failed, or what an author should know about
	// one that went through: a component that renders in the browser only,
	// a route left out because its page is no longer public.
	Errors []SitePublishError `json:"errors"`
}

// SitePublishError is one thing an author should know about a build. Page
// is empty for one that is about no page in particular.
type SitePublishError struct {
	Page    string `json:"page,omitempty"`
	Message string `json:"message"`
}
