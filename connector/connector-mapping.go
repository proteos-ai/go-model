package connectormodel

import (
	"time"

	"go.proteos.ai/model/common"
	metamodel "go.proteos.ai/model/meta"
)

// ConnectorMapping pairs one remote entity of one connector with one platform
// entity and says how objects flow between them. The engine in
// connector-service reads it for every connector event (inbound) and record
// event (outbound) of that pair. Identity is Key (PK org_id + key), like a
// connector manifest.
//
// One mapping owns a pair: only one ACTIVE mapping may exist per connector,
// connection, remote entity and entity, because two would keep separate links
// and both create the object. Other modules add fields to a pair through a
// ConnectorMappingExtension.
type ConnectorMapping struct {
	Key         string `json:"key" sortable:""`
	OrgId       string `json:"org_id"`
	Title       string `json:"title" sortable:""`
	Description string `json:"description"`
	// ModuleSlug is the module that shipped the mapping. It is cleared once an
	// admin edits the mapping, which then belongs to the org.
	ModuleSlug string `json:"module_slug" sortable:""`

	ConnectorKey string `json:"connector_key" sortable:""`
	// ConnectionId binds the mapping to one connection. Empty means every
	// connection of the connector in the org; a bound mapping replaces the
	// connector-wide one of the same pair for its connection.
	ConnectionId string `json:"connection_id"`
	// RemoteEntity is the `remote_entity` header value of the connector's
	// events ("contacts"); EntitySlug the data-service entity.
	RemoteEntity string `json:"remote_entity" sortable:""`
	EntitySlug   string `json:"entity_slug" sortable:""`

	Kind      ConnectorMappingKind      `json:"kind"`
	Direction ConnectorMappingDirection `json:"direction"`
	Status    ConnectorMappingStatus    `json:"status" sortable:""`
	// ActiveSince is when the mapping last became active. Events older than
	// it start nothing: enabling a mapping does not backfill.
	ActiveSince *time.Time `json:"active_since,omitempty"`

	// Match pairs existing objects once, before a link exists. The keys are
	// tried in order and the first that finds an object wins.
	Match []ConnectorMappingMatchKey `json:"match"`
	// Inbound and Outbound hold the rule per verb of their direction. A
	// direction the mapping does not have is nil.
	Inbound  *ConnectorMappingRules `json:"inbound,omitempty"`
	Outbound *ConnectorMappingRules `json:"outbound,omitempty"`
	// AttributeMappings is the merged list the engine runs: the mapping's own field
	// mappings plus every extension's, each contributed one stamped with
	// ExtensionKey by the server. Configured mappings only.
	AttributeMappings []ConnectorAttributeMapping `json:"attribute_mappings"`
	// ActionSlug names the mapping action: a function-service action of scope
	// connector_mapping. Action mappings only.
	ActionSlug string `json:"action_slug,omitempty"`
	// Operations overrides the connector's remote entity bindings for this
	// mapping, operation by operation.
	Operations *RemoteEntityOperations `json:"operations,omitempty"`

	CreatedAt time.Time      `json:"created_at" sortable:""`
	CreatedBy common.UserRef `json:"created_by"`
	UpdatedAt time.Time      `json:"updated_at" sortable:""`
	UpdatedBy common.UserRef `json:"updated_by"`
}

// ConnectorMappingEntity is one entity of one org whose record events a
// connector mapping reads.
type ConnectorMappingEntity struct {
	OrgId      string `json:"org_id"`
	EntitySlug string `json:"entity_slug"`
}

// ConnectorMappingKind is how a mapping turns one side into the other: field
// by field, or through a function-service action.
type ConnectorMappingKind string

const (
	ConnectorMappingKindConfigured ConnectorMappingKind = "configured"
	ConnectorMappingKindAction     ConnectorMappingKind = "action"
)

func (kind ConnectorMappingKind) IsValid() bool {
	switch kind {
	case ConnectorMappingKindConfigured, ConnectorMappingKindAction:
		return true
	}
	return false
}

// ConnectorMappingDirection is which way objects flow. Inbound is from the
// connected system into the platform.
type ConnectorMappingDirection string

const (
	ConnectorMappingDirectionInbound       ConnectorMappingDirection = "inbound"
	ConnectorMappingDirectionOutbound      ConnectorMappingDirection = "outbound"
	ConnectorMappingDirectionBidirectional ConnectorMappingDirection = "bidirectional"
)

func (direction ConnectorMappingDirection) IsValid() bool {
	switch direction {
	case ConnectorMappingDirectionInbound, ConnectorMappingDirectionOutbound, ConnectorMappingDirectionBidirectional:
		return true
	}
	return false
}

// Includes reports whether objects flow the given one-way direction.
func (direction ConnectorMappingDirection) Includes(oneWay ConnectorMappingDirection) bool {
	return direction == oneWay || direction == ConnectorMappingDirectionBidirectional
}

// ConnectorMappingStatus is the mapping's switch. Paused keeps the links and
// resumes where it stopped; inactive is the state a module-shipped mapping
// deploys in, because a mapping writes to an external system.
type ConnectorMappingStatus string

const (
	ConnectorMappingStatusActive   ConnectorMappingStatus = "active"
	ConnectorMappingStatusPaused   ConnectorMappingStatus = "paused"
	ConnectorMappingStatusInactive ConnectorMappingStatus = "inactive"
)

func (status ConnectorMappingStatus) IsValid() bool {
	switch status {
	case ConnectorMappingStatusActive, ConnectorMappingStatusPaused, ConnectorMappingStatusInactive:
		return true
	}
	return false
}

// ConnectorMappingMatchKey is one way to find the counterpart of an object
// that has no link yet: the record whose Attribute equals the remote entity's
// RemoteField, or the reverse.
type ConnectorMappingMatchKey struct {
	Attribute   string `json:"attribute"`
	RemoteField string `json:"remote_field"`
}

// ConnectorMappingRules says what one direction does per verb of the source
// object. Filter is a Liquid template that gates which objects get LINKED; an
// object that is linked keeps syncing whatever the filter says later.
type ConnectorMappingRules struct {
	OnCreated ConnectorMappingVerbRule `json:"on_created,omitempty"`
	OnUpdated ConnectorMappingVerbRule `json:"on_updated,omitempty"`
	OnDeleted ConnectorMappingVerbRule `json:"on_deleted,omitempty"`
	Filter    string                   `json:"filter,omitempty"`
	// Params and Returns declare what an ACTION mapping reads from the source
	// object of this direction and what it writes to the target, in the
	// attribute schema actions use. A nested attribute is a path
	// ("properties" with a member "email" is "properties.email"); an object
	// or array declared without members stands for everything below it.
	// Inbound, params are remote fields and returns are attributes; outbound,
	// the reverse. The engine hands the action only the declared params,
	// takes the source digest over them, and refuses output outside the
	// declared returns. Action mappings only.
	Params  []metamodel.Attribute `json:"params,omitempty"`
	Returns []metamodel.Attribute `json:"returns,omitempty"`
}

// ConnectorMappingVerbRule is what happens to the target when the source
// object was created, updated or deleted.
type ConnectorMappingVerbRule string

const (
	// Upsert writes the target whether it exists or not.
	ConnectorMappingVerbRuleUpsert ConnectorMappingVerbRule = "upsert"
	// Create creates a missing target. An existing one is linked and left as
	// it is.
	ConnectorMappingVerbRuleCreate ConnectorMappingVerbRule = "create"
	// Update writes an existing target and never creates one.
	ConnectorMappingVerbRuleUpdate ConnectorMappingVerbRule = "update"
	// Delete deletes the target. Deleted sources only.
	ConnectorMappingVerbRuleDelete ConnectorMappingVerbRule = "delete"
	// Ignore does nothing. A deleted source then leaves a tombstone link.
	ConnectorMappingVerbRuleIgnore ConnectorMappingVerbRule = "ignore"
)

// ConnectorAttributeMapping maps one attribute of the entity to one field of the
// remote entity. RemoteField is a dot-path into the remote entity
// ("properties.email").
type ConnectorAttributeMapping struct {
	Attribute   string `json:"attribute"`
	RemoteField string `json:"remote_field"`
	// Direction narrows the mapping's direction for this field. Empty means
	// the mapping's own.
	Direction ConnectorMappingDirection `json:"direction,omitempty"`
	// InboundTransform and OutboundTransform are Liquid templates over
	// `value`, `remote` and `record`. Empty copies the value.
	InboundTransform  string `json:"inbound_transform,omitempty"`
	OutboundTransform string `json:"outbound_transform,omitempty"`
	// WriteRule says when the target is written. Empty means always.
	WriteRule ConnectorMappingWriteRule `json:"write_rule,omitempty"`
	// ExtensionKey is the extension that contributed the field. The server
	// stamps it; a client-supplied value is never trusted.
	ExtensionKey string `json:"extension_key,omitempty"`
}

// ConnectorMappingWriteRule is when an attribute mapping writes its target.
type ConnectorMappingWriteRule string

const (
	ConnectorMappingWriteRuleAlways  ConnectorMappingWriteRule = "always"
	ConnectorMappingWriteRuleIfEmpty ConnectorMappingWriteRule = "if_empty"
)

// IsExtensionConnectorAttributeMapping reports whether a field in a mapping's
// merged list was contributed by an extension (it carries the stamp).
func IsExtensionConnectorAttributeMapping(field ConnectorAttributeMapping) bool {
	return field.ExtensionKey != ""
}

// StripExtensionConnectorAttributeMappings returns the mapping's own field
// mappings, order preserved. The server uses it to re-merge from the
// extension rows on every write, and the CLI to compare a host mapping
// against its own fields only. Always returns a fresh, non-nil slice.
func StripExtensionConnectorAttributeMappings(fields []ConnectorAttributeMapping) []ConnectorAttributeMapping {
	own := make([]ConnectorAttributeMapping, 0, len(fields))
	for _, field := range fields {
		if IsExtensionConnectorAttributeMapping(field) {
			continue
		}
		own = append(own, field)
	}
	return own
}
