package connectorapi

import (
	"go.proteos.ai/model/common"
	connectormodel "go.proteos.ai/model/connector"
)

type GetManyConnectorMappingsQuery struct {
	ConnectorKey *string `json:"connector_key" form:"connector_key" db:"connector_key"`
	ConnectionId *string `json:"connection_id" form:"connection_id" db:"connection_id"`
	RemoteEntity *string `json:"remote_entity" form:"remote_entity" db:"remote_entity"`
	EntitySlug   *string `json:"entity_slug" form:"entity_slug" db:"entity_slug"`
	Status       *string `json:"status" form:"status" db:"status"`
	ModuleSlug   *string `json:"module_slug" form:"module_slug" db:"module_slug"`
	common.Pagination
	common.Sorting
}

type GetManyConnectorMappingsResponse struct {
	Meta common.ResponseMeta               `json:"meta"`
	Data []connectormodel.ConnectorMapping `json:"data"`
}

type GetManyConnectorMappingExtensionsQuery struct {
	ConnectorMappingKey *string `json:"connector_mapping_key" form:"connector_mapping_key" db:"connector_mapping_key"`
	ModuleSlug          *string `json:"module_slug" form:"module_slug" db:"module_slug"`
	common.Pagination
	common.Sorting
}

type GetManyConnectorMappingExtensionsResponse struct {
	Meta common.ResponseMeta                        `json:"meta"`
	Data []connectormodel.ConnectorMappingExtension `json:"data"`
}

type GetManyConnectedRecordLinksQuery struct {
	ConnectorMappingKey *string `json:"connector_mapping_key" form:"connector_mapping_key" db:"connector_mapping_key"`
	ConnectionId        *string `json:"connection_id" form:"connection_id" db:"connection_id"`
	RemoteId            *string `json:"remote_id" form:"remote_id" db:"remote_id"`
	RecordId            *string `json:"record_id" form:"record_id" db:"record_id"`
	Status              *string `json:"status" form:"status" db:"status"`
	common.Pagination
	common.Sorting
}

type GetManyConnectedRecordLinksResponse struct {
	Meta common.ResponseMeta                  `json:"meta"`
	Data []connectormodel.ConnectedRecordLink `json:"data"`
}

type GetManyConnectorMappingFailuresQuery struct {
	ConnectorMappingKey *string `json:"connector_mapping_key" form:"connector_mapping_key" db:"connector_mapping_key"`
	ConnectionId        *string `json:"connection_id" form:"connection_id" db:"connection_id"`
	Direction           *string `json:"direction" form:"direction" db:"direction"`
	IsResolved          *bool   `json:"is_resolved" form:"is_resolved" db:"is_resolved"`
	common.Pagination
	common.Sorting
}

type GetManyConnectorMappingFailuresResponse struct {
	Meta common.ResponseMeta                      `json:"meta"`
	Data []connectormodel.ConnectorMappingFailure `json:"data"`
}

// UpsertConnectorMappingRequest is the whole definition of a connector
// mapping (PUT /connectors/v1/connector-mappings/:key), the module deploy
// target. It carries no status: a new mapping is created inactive, because a
// mapping writes to an external system, and a redeploy keeps the status the
// org set. connector_key, connection_id, remote_entity, entity_slug and kind
// are fixed after create.
type UpsertConnectorMappingRequest struct {
	Title        string                                    `json:"title"`
	Description  string                                    `json:"description,omitempty"`
	ModuleSlug   string                                    `json:"module_slug,omitempty"`
	ConnectorKey string                                    `json:"connector_key" validate:"required"`
	ConnectionId string                                    `json:"connection_id,omitempty"`
	RemoteEntity string                                    `json:"remote_entity" validate:"required"`
	EntitySlug   string                                    `json:"entity_slug" validate:"required"`
	Kind         connectormodel.ConnectorMappingKind       `json:"kind" validate:"required"`
	Direction    connectormodel.ConnectorMappingDirection  `json:"direction" validate:"required"`
	Match        []connectormodel.ConnectorMappingMatchKey `json:"match,omitempty"`
	Inbound      *connectormodel.ConnectorMappingRules     `json:"inbound,omitempty"`
	Outbound     *connectormodel.ConnectorMappingRules     `json:"outbound,omitempty"`
	// AttributeMappings are the mapping's own attribute mappings. AttributeMappings that extensions
	// contribute are kept by the server whatever this list holds.
	AttributeMappings []connectormodel.ConnectorAttributeMapping `json:"attribute_mappings,omitempty"`
	ActionSlug        string                                     `json:"action_slug,omitempty"`
	Operations        *connectormodel.RemoteEntityOperations     `json:"operations,omitempty"`
}

// UpdateConnectorMappingRequest is an admin's partial edit. A change to
// anything but the status takes the mapping over from the module that shipped
// it (module_slug is cleared).
type UpdateConnectorMappingRequest struct {
	Title             *string                                     `json:"title,omitempty"`
	Description       *string                                     `json:"description,omitempty"`
	Status            *connectormodel.ConnectorMappingStatus      `json:"status,omitempty"`
	Direction         *connectormodel.ConnectorMappingDirection   `json:"direction,omitempty"`
	Match             *[]connectormodel.ConnectorMappingMatchKey  `json:"match,omitempty"`
	Inbound           *connectormodel.ConnectorMappingRules       `json:"inbound,omitempty"`
	Outbound          *connectormodel.ConnectorMappingRules       `json:"outbound,omitempty"`
	AttributeMappings *[]connectormodel.ConnectorAttributeMapping `json:"attribute_mappings,omitempty"`
	Operations        *connectormodel.RemoteEntityOperations      `json:"operations,omitempty"`
}

// UpsertConnectorMappingExtensionRequest is the whole definition of an
// extension (PUT /connectors/v1/connector-mapping-extensions/:key).
// connector_mapping_key is fixed after create.
type UpsertConnectorMappingExtensionRequest struct {
	Title               string                                     `json:"title"`
	Description         string                                     `json:"description,omitempty"`
	ModuleSlug          string                                     `json:"module_slug,omitempty"`
	ConnectorMappingKey string                                     `json:"connector_mapping_key" validate:"required"`
	AttributeMappings   []connectormodel.ConnectorAttributeMapping `json:"attribute_mappings" validate:"required"`
}

type UpdateConnectorMappingExtensionRequest struct {
	Title             *string                                     `json:"title,omitempty"`
	Description       *string                                     `json:"description,omitempty"`
	AttributeMappings *[]connectormodel.ConnectorAttributeMapping `json:"attribute_mappings,omitempty"`
}

// PreviewConnectorMappingRequest runs a mapping's transform against a sample
// without writing anything (POST /connectors/v1/connector-mappings/:key/preview).
// Direction is inbound or outbound. The source of the direction is required:
// the remote object for inbound, the record for outbound. The other one is
// optional and stands for the current state of the target, which write rules
// such as if_empty read. Each side is given as a sample (Remote, Record) or as
// an id the service reads the object by (RemoteId, RecordId), not both.
//
// Definition previews an edit that is not saved: the parts a PATCH would
// change. The preview then runs on the mapping as that PATCH would store it,
// checked the same way, and stores nothing. It needs the connector-mappings
// write permission, as the PATCH does.
type PreviewConnectorMappingRequest struct {
	Direction connectormodel.ConnectorMappingDirection `json:"direction" validate:"required"`
	// Remote is a remote object as the connector's get method returns it.
	Remote map[string]any `json:"remote,omitempty"`
	// Record is a record's attribute values.
	Record map[string]any `json:"record,omitempty"`
	// RemoteId reads the remote object through the remote entity's get
	// operation, as the caller. It needs the connections read permission.
	RemoteId string `json:"remote_id,omitempty"`
	// RecordId reads the record as the caller.
	RecordId string `json:"record_id,omitempty"`
	// ConnectionId is the connection a connector-wide mapping is previewed
	// on. A mapping bound to a connection uses its own.
	ConnectionId string `json:"connection_id,omitempty"`
	// Definition is an unsaved edit of the mapping to preview. A status in
	// it is refused: a preview switches nothing.
	Definition *UpdateConnectorMappingRequest `json:"definition,omitempty"`
}

// PreviewConnectorMappingResponse is what the mapping would write. Inbound,
// Values holds attribute values by attribute; outbound, remote values by
// remote_field path.
type PreviewConnectorMappingResponse struct {
	// IsFilterPassed is false when the direction's filter would keep the
	// sample from being linked.
	IsFilterPassed bool `json:"is_filter_passed"`
	// IsSkipped: the action of an action mapping asked to write nothing for
	// the sample.
	IsSkipped bool           `json:"is_skipped,omitempty"`
	Values    map[string]any `json:"values"`
}

// InvokeConnectorMappingRequest is what connector-service's mapping engine
// hands the action of an action mapping
// (POST /functions/v1/connector-mappings/:slug/invoke); the guest SDK decodes
// it in fn.RegisterConnectorMapping. Source holds only the fields the
// direction declares in its params.
type InvokeConnectorMappingRequest struct {
	// Direction is inbound or outbound, never bidirectional.
	Direction    connectormodel.ConnectorMappingDirection `json:"direction"`
	Verb         connectormodel.RemoteEntityVerb          `json:"verb"`
	MappingKey   string                                   `json:"mapping_key"`
	RemoteEntity string                                   `json:"remote_entity"`
	EntitySlug   string                                   `json:"entity_slug"`
	Connection   InvokeConnectorMappingConnection         `json:"connection"`
	Link         InvokeConnectorMappingLink               `json:"link"`
	// Source is the remote object (inbound) or the record (outbound),
	// reduced to the declared params.
	Source map[string]any `json:"source"`
	// Target is the other side as it is now; nil when the pair is not linked
	// or the target was not read.
	Target map[string]any `json:"target"`
}

// InvokeConnectorMappingConnection names the connection without any of its
// credentials: the action calls connector methods through the platform.
type InvokeConnectorMappingConnection struct {
	Id           string `json:"id"`
	ConnectorKey string `json:"connector_key"`
}

// InvokeConnectorMappingLink holds the two ids of the pair. The target's id
// is empty while the pair is not linked.
type InvokeConnectorMappingLink struct {
	RemoteId string `json:"remote_id"`
	RecordId string `json:"record_id"`
}

// InvokeConnectorMappingResponse is the action's answer: the values to write,
// shaped like the direction's returns, or skip to write nothing.
type InvokeConnectorMappingResponse struct {
	Skip   bool           `json:"skip,omitempty"`
	Values map[string]any `json:"values,omitempty"`
}

// ResyncConnectorMappingRequest asks for everything a mapping syncs one way
// to be applied again (POST /connectors/v1/connector-mappings/:key/resync).
// Direction is inbound or outbound; a bidirectional mapping is resynced one
// way per call.
type ResyncConnectorMappingRequest struct {
	Direction connectormodel.ConnectorMappingDirection `json:"direction" validate:"required"`
}

// ResyncConnectorMappingResponse says what was started. The work itself runs
// in the background.
type ResyncConnectorMappingResponse struct {
	Direction connectormodel.ConnectorMappingDirection `json:"direction"`
	// ConnectionIds are the connections whose connector was asked to publish
	// the remote entity's objects again (inbound).
	ConnectionIds []string `json:"connection_ids,omitempty"`
	// Resync is the stored walk over the entity's records (outbound).
	Resync *connectormodel.ConnectorMappingResync `json:"resync,omitempty"`
}
