package agentapi

import agentmodel "go.proteos.ai/model/agent"

// McpCatalogItem is one catalog entry as an org sees it: whether installing it
// needs the org's own OAuth app, and the servers the org installed from it.
type McpCatalogItem struct {
	agentmodel.McpCatalogEntry
	// NeedsClient: installing takes the client ID and secret of the org's own
	// OAuth app (customer_client entries, and platform_client entries while the
	// platform's app is not configured).
	NeedsClient bool `json:"needs_client"`
	// SupportsDurable: durable agents can use the entry's server (an api_key
	// entry whose keys go in the vendor's own headers works only on embedded
	// and sandbox agents).
	SupportsDurable bool                     `json:"supports_durable"`
	Installations   []McpCatalogInstallation `json:"installations"`
}

// McpCatalogInstallation is a server an org installed from a catalog entry.
type McpCatalogInstallation struct {
	ServerKey string                        `json:"server_key"`
	Name      string                        `json:"name"`
	State     agentmodel.McpConnectionState `json:"state"`
}

// ListMcpCatalogResponse is the GET /mcp-catalog payload.
type ListMcpCatalogResponse struct {
	Data []McpCatalogItem `json:"data"`
	// RedirectUri is what an org registers as the redirect URI of its own OAuth app.
	RedirectUri string `json:"redirect_uri"`
	// ClientMetadataUrl is the client id of a CIMD connect, which a vendor admin
	// may have to allow (Affinity); empty when this deployment serves none.
	ClientMetadataUrl string `json:"client_metadata_url,omitempty"`
}

// InstallMcpCatalogEntryRequest installs a catalog entry. Inputs fill the
// entry's URL placeholders; ClientId and ClientSecret name the org's own OAuth
// app, required when the entry needs one and optional otherwise; Headers are
// the API keys of an api_key entry, by header name.
type InstallMcpCatalogEntryRequest struct {
	Inputs       map[string]string `json:"inputs,omitempty"`
	ClientId     string            `json:"client_id,omitempty"`
	ClientSecret string            `json:"client_secret,omitempty"`
	Headers      map[string]string `json:"headers,omitempty"`
}

// InstallMcpCatalogEntryResponse names the server the install created or
// reused, and the authorization URL that connects it. An api_key install is
// connected once it returns: it has no authorization URL.
type InstallMcpCatalogEntryResponse struct {
	ServerKey        string `json:"server_key"`
	AuthorizationUrl string `json:"authorization_url,omitempty"`
	State            string `json:"state,omitempty"`
}
