package agentmodel

// McpCatalogEntry is one pre-configured MCP server of the platform catalog: what
// an org installs with one press. The catalog is compiled into agent-service; an
// installed entry becomes an ordinary McpServer that remembers its CatalogKey.
type McpCatalogEntry struct {
	Key         string             `json:"key"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Category    McpCatalogCategory `json:"category"`
	// LogoUrl is a /connector-logos/ web asset or empty (the UI shows initials).
	LogoUrl string `json:"logo_url,omitempty"`
	// Url is the server address. It may hold {input} placeholders (a tenant
	// subdomain, a server name) the installer fills in from Inputs.
	Url      string             `json:"url"`
	Inputs   []McpCatalogInput  `json:"inputs,omitempty"`
	AuthMode McpCatalogAuthMode `json:"auth_mode"`
	// Headers are the secret fields of an api_key entry: what the installer
	// pastes, and the header each is sent in.
	Headers []McpCatalogHeader `json:"headers,omitempty"`
	Scopes  []string           `json:"scopes,omitempty"`
	DocsUrl string             `json:"docs_url"`
	// Prerequisites is what an admin must do at the vendor first (a plan, an
	// add-on, a toggle), shown before connecting.
	Prerequisites string `json:"prerequisites,omitempty"`
	IsBeta        bool   `json:"is_beta,omitempty"`
}

// McpCatalogInput is one placeholder of an entry's Url.
type McpCatalogInput struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Placeholder string `json:"placeholder,omitempty"`
}

// McpCatalogHeader is one secret an api_key entry sends on every request: the
// value goes into header Name, after Prefix ("Bearer " for a key the vendor
// takes as a bearer token).
type McpCatalogHeader struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Prefix string `json:"prefix,omitempty"`
}

// McpCatalogAuthMode is how an installed entry authenticates: which OAuth
// client it gets, or which keys it sends.
type McpCatalogAuthMode string

const (
	// McpCatalogAuthDcr: the vendor registers a client on connect (RFC 7591).
	McpCatalogAuthDcr McpCatalogAuthMode = "dcr"
	// McpCatalogAuthPlatformClient: the platform's own app registered with the
	// vendor; until it is configured, the org brings its own app.
	McpCatalogAuthPlatformClient McpCatalogAuthMode = "platform_client"
	// McpCatalogAuthCustomerClient: the org always registers its own app at the
	// vendor (per-tenant apps, admin-created connectors).
	McpCatalogAuthCustomerClient McpCatalogAuthMode = "customer_client"
	// McpCatalogAuthCimd: the vendor takes agent-service's client metadata
	// document as the client (CIMD); nothing is registered.
	McpCatalogAuthCimd McpCatalogAuthMode = "cimd"
	// McpCatalogAuthApiKey: the org pastes the vendor's API key (or keys), sent
	// in the entry's Headers on every request.
	McpCatalogAuthApiKey McpCatalogAuthMode = "api_key"
)

// McpCatalogCategory groups entries in the catalog.
type McpCatalogCategory string

const (
	McpCatalogCrm                   McpCatalogCategory = "crm"
	McpCatalogData                  McpCatalogCategory = "data"
	McpCatalogSalesEngagement       McpCatalogCategory = "sales_engagement"
	McpCatalogConversationIntel     McpCatalogCategory = "conversation_intelligence"
	McpCatalogMarketing             McpCatalogCategory = "marketing"
	McpCatalogCustomerSuccess       McpCatalogCategory = "customer_success"
	McpCatalogBillingSchedulingDocs McpCatalogCategory = "billing_scheduling_docs"
	McpCatalogProductAnalytics      McpCatalogCategory = "product_analytics"
	McpCatalogWork                  McpCatalogCategory = "work"
	McpCatalogWebResearch           McpCatalogCategory = "web_research"
	McpCatalogAds                   McpCatalogCategory = "ads"
)

// McpCatalogCategories is every category, in the order the catalog shows them.
var McpCatalogCategories = []McpCatalogCategory{
	McpCatalogCrm, McpCatalogData, McpCatalogSalesEngagement, McpCatalogConversationIntel,
	McpCatalogMarketing, McpCatalogCustomerSuccess, McpCatalogBillingSchedulingDocs,
	McpCatalogProductAnalytics, McpCatalogWork, McpCatalogWebResearch, McpCatalogAds,
}
