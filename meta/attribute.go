package metamodel

import "go.proteos.ai/model/common"

// AttributeType represents JSON Schema compatible types plus extensions
type AttributeType string

const (
	AttributeTypeString  AttributeType = "string"
	AttributeTypeNumber  AttributeType = "number"
	AttributeTypeInteger AttributeType = "integer"
	AttributeTypeBoolean AttributeType = "boolean"

	AttributeTypeDatetime AttributeType = "datetime" // Date time values
	AttributeTypeEnum     AttributeType = "enum"     // Inline enum definition
	AttributeTypeArray    AttributeType = "array"    // Array of items
	AttributeTypeObject   AttributeType = "object"   // Nested object

	AttributeTypeRelation       AttributeType = "relation"        // Foreign-key reference to another entity
	AttributeTypeUser           AttributeType = "user"            // Reference to a platform user (account-service)
	AttributeTypePrincipal      AttributeType = "principal"       // Reference to anything that can hold access: user | team | org
	AttributeTypeCurrency       AttributeType = "currency"        // Monetary amount in a currency: {amount, currency_code}
	AttributeTypeKnowledgeText  AttributeType = "knowledge-text"  // Long text stored as a knowledge node; record holds {id}
	AttributeTypeFile           AttributeType = "file"            // Reference to a stored file (storage-service); record holds {id, name}
	AttributeTypeContactAddress AttributeType = "contact-address" // Canonical digital endpoint (email | phone | linkedin); scalar string, binds the record to a conversation contact
)

// Attribute represents a typed property of an entity. Mirrors the JSON
// Schema-ish shape the platform uses; `Meta` carries the type-specific
// validation/config (see the AttributeMeta variants).
type Attribute struct {
	Name        string        `json:"name"`
	Type        AttributeType `json:"type"`
	Label       string        `json:"label,omitempty"`
	Description string        `json:"description,omitempty"`

	// Validation flags
	IsRequired bool `json:"is_required"`         // Is this field required?
	IsNullable bool `json:"is_nullable"`         // Can be null?
	IsUnique   bool `json:"is_unique,omitempty"` // Must be unique across records

	// RequiredWhen makes the attribute required while the record matches this
	// filter (lost_reason when stage is lost). Evaluated on the record itself,
	// so its fields name this entity's top-level attributes. data-service
	// enforces it and IsRequired on every write; nil = no condition.
	RequiredWhen *common.FilterGroup `json:"required_when,omitempty"`

	// IsReadOnly marks server-managed fields (id, created_at, updated_at). These
	// are surfaced in schemas but rejected on create/update payloads.
	IsReadOnly bool `json:"is_read_only,omitempty"` // Field cannot be modified after creation

	// IsPlatformManaged marks fields whose lifecycle the platform controls — the
	// canonical platform attributes (id, created_at, updated_at, created_by,
	// updated_by). They are auto-added to every entity and cannot be removed or
	// redefined by users without elevated permission. This is the cross-cutting
	// "platform-managed" flag (the same concept will later mark platform-managed
	// entities, permissions, etc.).
	IsPlatformManaged bool `json:"is_platform_managed,omitempty"`

	// ExtensionKey is the server-stamped back-reference to the entity extension
	// that contributes this attribute to its host entity (see EntityExtension).
	// Set only when the host's attribute list is materialized; any
	// client-supplied value is stripped and re-derived from the extension rows,
	// so a client can neither forge nor drop a contributed attribute. Empty for
	// the entity's own attributes and for platform attributes.
	ExtensionKey string `json:"extension_key,omitempty"`

	// Restrictions gates reading and writing this attribute independently of
	// the record's own access. nil is today's behaviour: unrestricted.
	//
	// Stored inside the attribute definition (JSONB), so adding a restriction
	// needs no migration.
	Restrictions *AttributeRestrictions `json:"restrictions,omitempty"`

	// === Type-specific metadata ===
	// The concrete type is determined by the Type field
	Meta any `json:"meta,omitempty"`

	// === Defaults ===
	// DefaultValue carries the attribute's default; serialised as `default_value`
	// on the wire (the meta map preserves the original).
	DefaultValue any `json:"default_value,omitempty"`

	// Options is the legacy/raw attribute config map (kept for compatibility
	// with callers that read the unstructured shape).
	Options map[string]any `json:"options,omitempty"`
}
