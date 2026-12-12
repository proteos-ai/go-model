package metamodel

import (
	"go.proteos.ai/model/common"
	"time"
)

// Entity represents a metadata entity definition with its attributes
type Entity struct {
	Slug     string `json:"slug" sortable:""`
	OrgId    string `json:"org_id" sortable:""`
	Name     string `json:"name" sortable:""`
	IsRemote bool   `json:"is_remote" sortable:""`
	// PublicRecordAccess is the set of operations ALL records of this entity
	// are exposed for on the UNAUTHENTICATED public surface. Today only
	// ["read"] is honored: records become world-readable via
	// GET /data/v1/public/orgs/:orgId/records/:slug… (the entity definition is
	// implicitly readable too, via GET /meta/v1/public/orgs/:orgId/entities/:slug,
	// so the records can be interpreted). `write` and `delete` are reserved
	// (rejected until their backends land). Empty = fully private (default).
	PublicRecordAccess common.PublicAccess `json:"public_record_access"`
	// ContactBinding governs how records bind to conversation-service
	// contacts through their contact-address attributes (duplicate_policy
	// reject | flag). Meaningful only when the entity declares >= 1
	// contact-address attribute, and stored only when explicitly declared —
	// nil (the common case) means no binding was configured and writes apply
	// the effective default, flag. Read it via
	// metamodel.EffectiveDuplicatePolicy, never off the pointer directly.
	ContactBinding *ContactBinding `json:"contact_binding,omitempty"`
	ModuleSlug     string          `json:"module_slug" sortable:""`
	// ManagedBy is who controls the definition. Only a platform admin may
	// change or delete a platform-managed entity; everyone with record access
	// still reads and writes its records, and an org may still extend it.
	ManagedBy     common.ManagedBy `json:"managed_by" sortable:""`
	Description   string           `json:"description" sortable:""`
	TitleTemplate string           `json:"title_template" sortable:""`
	Attributes    []Attribute      `json:"attributes"`
	// UniqueConstraints are the entity's composite (2+ attribute) unique
	// constraints. One-attribute constraints are `is_unique` on the attribute;
	// metamodel.EffectiveUniqueConstraints folds both into the list
	// data-service enforces. Omitted on the wire when empty, so a manifest
	// that never declares one reads back without drift.
	UniqueConstraints []UniqueConstraint `json:"unique_constraints,omitempty"`
	CreatedAt         time.Time          `json:"created_at" sortable:""`
	CreatedBy         common.UserRef     `json:"created_by" sortable:""`
	UpdatedAt         time.Time          `json:"updated_at" sortable:""`
	UpdatedBy         common.UserRef     `json:"updated_by" sortable:""`
}

type EntityWithSchema struct {
	Entity
	Schema any `json:"schema,omitempty"`
}
