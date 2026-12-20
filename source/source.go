// Package source holds the wire shapes of source-service: the Git repositories
// Proteos hosts for an org's module source, so that building modules needs no
// external Git provider.
//
// The word is always "source repository" (`source_repository`): bare
// "repository" already names every service's persistence port, and bare
// "source" says where a value came from in a dozen other models.
package source

import (
	"net/url"
	"time"
)

// DefaultSlug is the source repository an org's modules live in unless it
// creates others. `pro repo clone` without a name creates it on first use.
const DefaultSlug = "modules"

// SourceRepository is one Git repository of an org, addressed by its slug.
// source-service keeps no record of its own: every field is read from the Git
// store, which is why there is no created_by.
type SourceRepository struct {
	OrgId         string `json:"org_id"`
	Slug          string `json:"slug"`
	Description   string `json:"description"`
	DefaultBranch string `json:"default_branch"`
	// IsEmpty is true until the first push.
	IsEmpty   bool      `json:"is_empty"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UpsertSourceRepositoryRequest is the body of
// PUT /source/v1/source-repositories/:slug. A nil Description leaves an
// existing repository's description alone.
type UpsertSourceRepositoryRequest struct {
	Description *string `json:"description,omitempty"`
}

// UpsertSourceRepositoryResult is the repository after an upsert. IsCreated
// tells a first use from a repeat.
type UpsertSourceRepositoryResult struct {
	SourceRepository
	IsCreated bool `json:"is_created"`
}

// GitPathPrefix is where source-service serves Git over HTTP, on the same
// host as the rest of the platform API.
const GitPathPrefix = "/source/git"

// GitPath is the path of a source repository's Git remote under the platform
// API's address: `<api-url>/source/git/<org-id>/<slug>.git`. Clients build
// the remote from the API address they already hold, so the address git's
// credential helper answers for and the address git talks to are one value.
func GitPath(orgId string, slug string) string {
	return GitPathPrefix + "/" + url.PathEscape(orgId) + "/" + url.PathEscape(slug) + ".git"
}
