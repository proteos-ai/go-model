package metamodel

import (
	"go.proteos.ai/model/common"
	"time"
)

// ComponentRuntime says where a component's code runs in the web app.
type ComponentRuntime string

const (
	// ComponentRuntimeEmbedded runs the component inside the app's own page,
	// as part of its React tree: no frame to boot, and the page's pointer and
	// keyboard events reach it.
	ComponentRuntimeEmbedded ComponentRuntime = "embedded"
	// ComponentRuntimeSandboxed runs the component in its own frame.
	ComponentRuntimeSandboxed ComponentRuntime = "sandboxed"
)

// ComponentRuntimeOf is the fastest runtime a component may use, by who
// manages its module: embedded for code the org or the platform shipped,
// sandboxed for everything else. Pass the zero ManagedBy for a component
// whose module was not found; it is sandboxed.
//
// Pure.
func ComponentRuntimeOf(moduleManagedBy common.ManagedBy) ComponentRuntime {
	if moduleManagedBy.MayRunEmbedded() {
		return ComponentRuntimeEmbedded
	}
	return ComponentRuntimeSandboxed
}

type Component struct {
	Slug        string `json:"slug" sortable:""`
	OrgId       string `json:"org_id" sortable:""`
	Name        string `json:"name" sortable:""`
	ModuleSlug  string `json:"module_slug" sortable:""`
	Description string `json:"description" sortable:""`
	// BundleFileId points at the compiled, single-file ESM bundle in
	// storage-service (logical reference; storage lives in another service's DB,
	// so no enforced FK). Served back via GET /api/v1/components/:slug/bundle.
	BundleFileId string `json:"bundle_file_id" sortable:""`
	// SourceFileId points at a tar.gz of the component's source directory in
	// storage-service, kept for provenance / rebuild. Not served to the runtime.
	SourceFileId string `json:"source_file_id" sortable:""`
	// BundleChecksum is the content address of the compiled ESM bundle in
	// canonical "<algo>:<hex>" form (see common.FormatChecksum), stamped
	// server-side at deploy time (never client-supplied). Lets the CLI's
	// plan/deploy diff skip re-uploading an unchanged bundle. Empty on rows
	// deployed before checksum stamping.
	BundleChecksum string `json:"bundle_checksum,omitempty"`
	// PropsSchema is the component's JSON Schema (jsonb). Drives the
	// page-designer's props editor and runtime prop validation.
	PropsSchema map[string]any `json:"props_schema"`
	// IsPublic opts the component into UNAUTHENTICATED serving: its compiled
	// bundle becomes world-downloadable via
	// `GET /meta/v1/public/orgs/{orgId}/components/{slug}/bundle`, and public
	// (type='public') pages may only reference public components — enforced at
	// page save. It is also the author's declaration that the component is
	// written for the restricted public sdk (only
	// `functions.actions.invokePublic` reaches the platform on a public page).
	// Defaults to false.
	IsPublic bool `json:"is_public"`
	// ReservedHeight is the height in px the host reserves for a placement of
	// this component before it has rendered, when the page element sets no
	// `reserved_height` of its own and no earlier visit is remembered: what
	// the author knows the loading state and typical content need. Declared
	// in the component's manifest.json; 0 = undeclared (the host default).
	ReservedHeight int `json:"reserved_height,omitempty"`
	// Runtime is where the component may run (see ComponentRuntimeOf). It is
	// not a column: the component service works it out on every read from the
	// module's managed_by, so restamping a module moves its components at
	// once. Empty on a value that did not come through the service.
	Runtime   ComponentRuntime `json:"runtime,omitempty" bun:"-"`
	CreatedAt time.Time        `json:"created_at" sortable:""`
	CreatedBy common.UserRef   `json:"created_by" sortable:""`
	UpdatedAt time.Time        `json:"updated_at" sortable:""`
	UpdatedBy common.UserRef   `json:"updated_by" sortable:""`
}
