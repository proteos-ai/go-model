package common

const (
	ContextTagSource     = "source"
	ContextTagToken      = "token"
	ContextTagOrgId      = "orgId"
	ContextTagAuthMethod = "authMethod"
	// ContextTagOrigin carries the request's Origin (see origin.go).
	ContextTagOrigin = "origin"
	// ContextTagConnectorMappingKey carries the connector mapping a connector
	// request acts for (see HeaderConnectorMappingKey).
	ContextTagConnectorMappingKey = "connectorMappingKey"
	// ContextTagPlatformRoles carries the token's platform roles, mirrored off
	// the claims so a reader needs no second lookup. Only populated on the JWT
	// path — see auth.PlatformAdminFromToken.
	ContextTagPlatformRoles = "platformRoles"
)
