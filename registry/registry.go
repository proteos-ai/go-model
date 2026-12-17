// Package registry holds the wire shapes of registry-service: the module
// registry customers see as the Marketplace. A Publisher (an org) owns
// Listings (`publisher/slug`); each Listing has immutable Releases, one per
// version, and each Release carries an outline of ReleaseItems.
//
// "Module" keeps meaning a module deployed in an org (metadata-service). The
// registry never says module for its own records: a Listing is the catalog
// entry, a Release one published version of it.
package registry

import (
	"time"

	"go.proteos.ai/model/common"
)

// Visibility says who can see and install a Listing.
type Visibility string

const (
	// VisibilityPrivate: only the publisher org.
	VisibilityPrivate Visibility = "private"
	// VisibilityShared: the publisher org plus orgs holding an access grant.
	VisibilityShared Visibility = "shared"
	// VisibilityPublic: everyone; review-gated.
	VisibilityPublic Visibility = "public"
)

// Publisher is an org that publishes listings, addressed by its key
// (`proteos`). One publisher per org.
type Publisher struct {
	Key        string         `json:"key"`
	OrgId      string         `json:"org_id"`
	Name       string         `json:"name"`
	IsVerified bool           `json:"is_verified"`
	CreatedAt  time.Time      `json:"created_at"`
	CreatedBy  common.UserRef `json:"created_by"`
	UpdatedAt  time.Time      `json:"updated_at"`
	UpdatedBy  common.UserRef `json:"updated_by"`
}

// Listing is one module in the registry, `publisher/slug`. Name, description
// and visibility follow the latest publish; LatestVersion is the highest
// release that is not deprecated (empty while none is).
type Listing struct {
	Publisher     string         `json:"publisher"`
	Slug          string         `json:"slug"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Visibility    Visibility     `json:"visibility"`
	LatestVersion string         `json:"latest_version"`
	CreatedAt     time.Time      `json:"created_at"`
	CreatedBy     common.UserRef `json:"created_by"`
	UpdatedAt     time.Time      `json:"updated_at"`
	UpdatedBy     common.UserRef `json:"updated_by"`
	// MatchedItems is set only on a listing search with a search term or a
	// kind: the items of the latest release that matched, so a caller sees
	// why the listing was found.
	MatchedItems []ReleaseItem `json:"matched_items,omitempty"`
}

// Release is one immutable version of a listing. The source archive itself
// is never part of this shape; SourceSha256 identifies it so republishing
// the same source is a no-op and different source under the same version is
// refused.
type Release struct {
	Publisher    string            `json:"publisher"`
	Slug         string            `json:"slug"`
	Version      string            `json:"version"`
	Dependencies map[string]string `json:"dependencies"`
	// Extends lists the host entities the release adds attributes to.
	Extends []string `json:"extends"`
	// Connectors lists the connector keys the release's mappings need.
	Connectors      []string       `json:"connectors"`
	SourceSha256    string         `json:"source_sha256"`
	SourceSizeBytes int64          `json:"source_size_bytes"`
	Items           []ReleaseItem  `json:"items"`
	DeprecatedAt    *time.Time     `json:"deprecated_at,omitempty"`
	PublishedAt     time.Time      `json:"published_at"`
	PublishedBy     common.UserRef `json:"published_by"`
}

// ReleaseItem is one line of a release's outline: what the release contains,
// never how it is built (no attributes, layouts, code or prompt text).
type ReleaseItem struct {
	Kind    string `json:"kind"`
	Key     string `json:"key"`
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

// ListingDetail is a listing with its releases, newest first.
type ListingDetail struct {
	Listing
	Releases []Release `json:"releases"`
}

// CreatePublisherRequest registers the caller's org as a publisher.
type CreatePublisherRequest struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// PublishReleaseRequest is the metadata part of a publish; the source archive
// (tar.gz of the module folder) travels beside it as the `source` file.
type PublishReleaseRequest struct {
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Visibility   Visibility        `json:"visibility"`
	Version      string            `json:"version"`
	Dependencies map[string]string `json:"dependencies"`
	Extends      []string          `json:"extends"`
	Connectors   []string          `json:"connectors"`
	Items        []ReleaseItem     `json:"items"`
}

// PublishReleaseResult says whether the publish stored a new release or
// found the identical one already there.
type PublishReleaseResult struct {
	Release   Release `json:"release"`
	IsCreated bool    `json:"is_created"`
}

// InstallOperation is what an install run does to the org.
type InstallOperation string

const (
	InstallOperationInstall InstallOperation = "install"
	// InstallOperationUninstall removes the module with `pro module remove`.
	InstallOperationUninstall InstallOperation = "uninstall"
)

// UninstallRequest is the body of an uninstall. Entities and their records
// are kept unless DeleteEntities is set.
type UninstallRequest struct {
	DeleteEntities bool `json:"delete_entities"`
}

// InstallStatus is where an install run is.
type InstallStatus string

const (
	InstallStatusRunning   InstallStatus = "running"
	InstallStatusSucceeded InstallStatus = "succeeded"
	// InstallStatusFailed covers a failed build or deploy, a timeout, and a
	// run stopped by an operator; Error says which.
	InstallStatusFailed InstallStatus = "failed"
)

// Install is one run that installs a release into an org: a build pod
// builds the release's source against the org and deploys it. At most one
// install of a listing runs per org at a time, which WorkflowId enforces.
// Starting an install returns it without a status; reading it returns the
// latest run's status.
type Install struct {
	WorkflowId string `json:"workflow_id"`
	OrgId      string `json:"org_id"`
	Publisher  string `json:"publisher"`
	Slug       string `json:"slug"`
	// Version is the installed release; empty for an uninstall.
	Version   string           `json:"version"`
	Operation InstallOperation `json:"operation"`
	Status    InstallStatus    `json:"status,omitempty"`
	StartedAt *time.Time       `json:"started_at,omitempty"`
	ClosedAt  *time.Time       `json:"closed_at,omitempty"`
	// Error is why a failed run failed, with the end of the build log.
	Error string `json:"error,omitempty"`
}
