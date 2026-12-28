package common

import "context"

// Origin is the channel a request came through: what a person or system used
// to reach the platform. The Authenticate middleware sets it once per request
// (ContextTagOrigin); usage meters carry it as the origin dimension.
type Origin string

// Edge origins: requests from outside the cluster, through the public gateway.
const (
	// OriginUi is the web app (an interactive Auth0 session).
	OriginUi Origin = "ui"
	// OriginApi is a request authenticated with a pak_ API key.
	OriginApi Origin = "api"
	// OriginMcp is a request made by mcp-service on behalf of an MCP client.
	OriginMcp Origin = "mcp"
	// OriginCli is the Proteos CLI (its own Auth0 client).
	OriginCli Origin = "cli"
)

// Internal origins: service-to-service requests inside the cluster. The
// calling service declares itself with HeaderOrigin; an undeclared internal
// request is OriginSystem.
const (
	OriginWorkflow  Origin = "workflow"
	OriginConnector Origin = "connector"
	OriginAgent     Origin = "agent"
	OriginFunction  Origin = "function"
	OriginSystem    Origin = "system"
)

const (
	// HeaderEdge is set by the public gateway on every request it routes in
	// (it overwrites any client value). Its presence is what makes a request
	// an edge request: internal calls reach services directly, without it.
	HeaderEdge = "X-Proteos-Edge"
	// HeaderOrigin is how an internal caller declares its origin. It is
	// honoured only on internal requests, so a client outside the cluster
	// cannot relabel its traffic.
	HeaderOrigin = "X-Proteos-Origin"
	// HeaderConnectorMappingKey names the connector mapping a write is made
	// for. connector-service sets it on the records it writes, and
	// data-service copies it onto the record's event, so the mapping can tell
	// its own writes from everyone else's. Honoured only on a request whose
	// origin is OriginConnector.
	HeaderConnectorMappingKey = "X-Proteos-Connector-Mapping-Key"
	// HeaderCallContactIds says that a request is made for an agent on a phone
	// call, and which contact is on the line: its id and the ids of contacts
	// merged into it, separated by commas (CallContactUnknown for nobody known). knowledge-service then hides the spaces of all other contacts. It
	// only ever takes access away, so it is honoured from anybody.
	HeaderCallContactIds = "X-Proteos-Call-Contact-Ids"
	// CallContactUnknown is the HeaderCallContactIds of a call with nobody we know.
	CallContactUnknown = "unknown"
)

// IsEdge reports whether the origin is one of the gateway's.
func (origin Origin) IsEdge() bool {
	switch origin {
	case OriginUi, OriginApi, OriginMcp, OriginCli:
		return true
	}
	return false
}

// InternalOrigin maps a declared HeaderOrigin value to an internal origin;
// anything else (empty, unknown, an edge value) is OriginSystem.
func InternalOrigin(declared string) Origin {
	switch origin := Origin(declared); origin {
	case OriginWorkflow, OriginConnector, OriginAgent, OriginFunction:
		return origin
	}
	return OriginSystem
}

// OriginFrom reads the request's origin; empty when no middleware set it
// (background work outside a request).
func OriginFrom(ctx context.Context) Origin {
	origin, _ := ctx.Value(ContextTagOrigin).(Origin)
	return origin
}

// ConnectorMappingKeyFrom reads the connector mapping the request acts for;
// empty for every request that is not a connector mapping's write.
func ConnectorMappingKeyFrom(ctx context.Context) string {
	key, _ := ctx.Value(ContextTagConnectorMappingKey).(string)
	return key
}
