package connectormodel

import (
	"slices"
	"time"

	"go.proteos.ai/model/common"
	metamodel "go.proteos.ai/model/meta"
)

// ConnectorManifest describes one connector TYPE (google-calendar, a
// customer's vertex-tax, …): how it authenticates, what a connection of it
// needs configured, and which methods it exposes. Pre-built manifests are
// seeded at boot from the compiled-in Go registry (OrgId "" = platform-global,
// the workflow_node_types convention); custom manifests are upserted per org
// by module deploy.
//
// Ubiquitous naming: a CONNECTOR is the integration type (manifest/adapter),
// a CONNECTION is one configured instance, a METHOD is one callable operation.
// Same words in DB/Go/wire/SDK/UI.
type ConnectorManifest struct {
	Key         string `json:"key" sortable:""`
	OrgId       string `json:"org_id" sortable:""`
	Title       string `json:"title" sortable:""`
	Description string `json:"description,omitempty"`
	Icon        string `json:"icon,omitempty"`
	// LogoUrl points at the connector's brand logo: an https URL or an
	// app-relative path (pre-built logos ship as web static assets under
	// /connector-logos/). Optional; the UI falls back to Icon.
	LogoUrl        string         `json:"logo_url,omitempty"`
	CredentialKind CredentialKind `json:"credential_kind"`
	// SupportedCredentialKinds lists every kind a connection of this connector
	// may use; empty means exactly [CredentialKind] (single-kind connectors
	// never set it). CredentialKind stays the primary/default kind and must be
	// a member. Read through EffectiveCredentialKinds.
	SupportedCredentialKinds []CredentialKind `json:"supported_credential_kinds,omitempty"`
	// OAuth carries the provider config the broker needs; required when
	// oauth is a supported kind, nil otherwise.
	OAuth *OAuthConfig `json:"oauth,omitempty"`
	// ServiceAccount carries the service-account wiring; required when
	// service_account is a supported kind, nil otherwise.
	ServiceAccount *ServiceAccountConfig `json:"service_account,omitempty"`
	// ConfigSchema declares the user-supplied part of Connection.Settings in
	// the platform's attribute language, so the UI can render a form and the
	// service can validate.
	ConfigSchema []metamodel.Attribute `json:"config_schema,omitempty"`
	Methods      []MethodDeclaration   `json:"methods"`
	// RemoteEntities index which methods are the CRUD verbs of each remote
	// entity (see RemoteEntityDeclaration). Read through RemoteEntity.
	RemoteEntities []RemoteEntityDeclaration `json:"remote_entities,omitempty"`
	// Ingest declares the inbound handlers of a custom connector. nil for a
	// connector without ingest and for pre-built connectors.
	Ingest *IngestDeclaration `json:"ingest,omitempty"`
	// OutboundCallsPerSecond is how many calls a second connector mappings
	// make on ONE connection of this connector when they write record
	// changes to it, across all replicas. Set it to what the vendor allows
	// one account. 0 means the platform's default (10); at most
	// MaxOutboundCallsPerSecond.
	OutboundCallsPerSecond int `json:"outbound_calls_per_second,omitempty"`
	// SetupLink points the person connecting at a step to finish in the
	// provider before authorizing, shown by the connect wizard (Salesforce:
	// install the Proteos package, which carries the OAuth app). nil when
	// there is none.
	SetupLink *SetupLink `json:"setup_link,omitempty"`
	// Capabilities are coarse, provider-neutral tags a first-party service
	// filters the catalog by ("calendar": the connector's grant can drive
	// scheduling-service's calendar mirror). snake_case, unique; declared by
	// the manifest, never derived from methods.
	Capabilities []string `json:"capabilities,omitempty"`
	// OAuthRedirectUri is COMPUTED on API reads (never stored): the broker's
	// single per-environment callback the provider app must whitelist. Shown
	// in the connect wizard so operators can register it without digging
	// through deployment config.
	OAuthRedirectUri string `json:"oauth_redirect_uri,omitempty"`
	// IngestWebhookUrl is COMPUTED on API reads (never stored): the address
	// the vendor of a custom connector with a webhook handler calls. Set
	// where a webhook is registered by hand in the vendor's app.
	IngestWebhookUrl string `json:"ingest_webhook_url,omitempty"`
	// HasDefaultAppCredentials is COMPUTED on API reads (never stored): true
	// when the environment ships platform-default OAuth app credentials for
	// this connector's variable keys, so the connect wizard can skip
	// collecting them. Org variables always override the platform default.
	HasDefaultAppCredentials bool            `json:"has_default_app_credentials,omitempty"`
	Origin                   ConnectorOrigin `json:"origin" sortable:""`
	// ModuleSlug names the deploying module when Origin is custom; empty for
	// pre-built connectors.
	ModuleSlug string          `json:"module_slug,omitempty"`
	Status     ConnectorStatus `json:"status" sortable:""`
	CreatedAt  time.Time       `json:"created_at" sortable:""`
	CreatedBy  common.UserRef  `json:"created_by"`
	UpdatedAt  time.Time       `json:"updated_at" sortable:""`
	UpdatedBy  common.UserRef  `json:"updated_by"`
}

// MaxOutboundCallsPerSecond is the most a connector may declare as its
// OutboundCallsPerSecond.
const MaxOutboundCallsPerSecond = 1000

// EffectiveCredentialKinds resolves the supported-kinds list: an unset list
// means the connector supports exactly its primary CredentialKind.
func (manifest ConnectorManifest) EffectiveCredentialKinds() []CredentialKind {
	if len(manifest.SupportedCredentialKinds) == 0 {
		return []CredentialKind{manifest.CredentialKind}
	}
	return manifest.SupportedCredentialKinds
}

// HasCredentialKind reports whether connections of this connector may use kind.
func (manifest ConnectorManifest) HasCredentialKind(kind CredentialKind) bool {
	return slices.Contains(manifest.EffectiveCredentialKinds(), kind)
}

// ConnectorOrigin distinguishes compiled-in Go connectors from module-deployed
// wasm connectors. It decides which method executor runs an invocation.
type ConnectorOrigin string

// CapabilityCalendar tags a connector whose grant can be used for the
// platform calendar mirror (google-calendar, microsoft-calendar).
const CapabilityCalendar = "calendar"

// CapabilityAgentSandbox tags a connector whose user-scope connection is a
// person's own account that an agent sandbox session acts with on their
// behalf (github, claude-code).
const CapabilityAgentSandbox = "agent_sandbox"

// CapabilityEnrichment tags a connector whose connection enrichment-service
// can run a waterfall step on: the org's own account at a data vendor (clay).
const CapabilityEnrichment = "enrichment"

const (
	ConnectorOriginPreBuilt ConnectorOrigin = "pre_built"
	ConnectorOriginCustom   ConnectorOrigin = "custom"
)

// ConnectorStatus: pre-built manifests flip to inactive when the compiled-in
// registry no longer ships them (descriptorsync semantics); custom manifests
// flip on module deactivation.
type ConnectorStatus string

const (
	ConnectorStatusActive   ConnectorStatus = "active"
	ConnectorStatusInactive ConnectorStatus = "inactive"
)

// OAuthConfig is the per-provider OAuth wiring the broker executes. The OAuth
// APP credentials (client id/secret) are deliberately NOT stored here: they
// are metadata-service variables, referenced by key, resolved per org at
// install/refresh time — app credentials are variables, tokens are
// connections (Connector Platform D2).
type OAuthConfig struct {
	AuthUrl  string   `json:"auth_url"`
	TokenUrl string   `json:"token_url"`
	Scopes   []string `json:"scopes"`
	// AuthParams are extra authorization-URL query params some providers need
	// (access_type=offline, prompt=consent, tenant hints, …).
	AuthParams    map[string]string `json:"auth_params,omitempty"`
	IsPkceEnabled bool              `json:"is_pkce_enabled,omitempty"`
	// ClientIdVariableKey / ClientSecretVariableKey name the metadata-service
	// variables holding the OAuth app credentials for the org.
	ClientIdVariableKey     string `json:"client_id_variable_key"`
	ClientSecretVariableKey string `json:"client_secret_variable_key"`
	// IdentityProbe derives external_account_id + display_name after the code
	// exchange; nil means the connection keeps an empty external identity.
	IdentityProbe *IdentityProbe `json:"identity_probe,omitempty"`
	// TokenResponseFields lists the non-secret, provider-specific string
	// fields of the token response the broker keeps on the credentials as
	// ProviderMetadata (Salesforce: instance_url, id). Fields not listed are
	// dropped. Never list a secret here: metadata is not redacted.
	TokenResponseFields []string `json:"token_response_fields,omitempty"`
	// LoginHost lets each connection choose the provider host its OAuth
	// flow runs against (Salesforce: login.salesforce.com, a sandbox's
	// test.salesforce.com, or the org's My Domain). AuthUrl, TokenUrl and
	// IdentityProbe.Url then contain the LoginHostPlaceholder.
	LoginHost *LoginHostConfig `json:"login_host,omitempty"`
}

// SetupLink is a step in the provider the connect wizard links to before
// the connection is authorized. Url is https; with an OAuth LoginHost config
// it may start with https://{login_host}/, and the wizard fills in the host
// the person entered for the connection.
type SetupLink struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	Url         string `json:"url"`
}

// LoginHostPlaceholder marks where the connection's login host goes in the
// OAuth URLs of a manifest with a LoginHost config.
const LoginHostPlaceholder = "{login_host}"

// LoginHostConfig names the connection setting that holds the login host and
// the host suffixes it may end with, so a connection can never send its
// client secret or refresh token to a host outside the provider's domains.
type LoginHostConfig struct {
	SettingKey string `json:"setting_key"`
	// Default applies when the connection leaves the setting empty.
	Default string `json:"default,omitempty"`
	// AllowedSuffixes each start with a dot, such as ".salesforce.com".
	AllowedSuffixes []string `json:"allowed_suffixes"`
}

// ServiceAccountConfig is the per-connector service-account wiring. Like the
// OAuth app credentials, the SA key itself is a metadata-service variable —
// KeyVariableKey names the DEFAULT variable; each connection may point at a
// different one via settings["service_account_key_variable"], so one org can
// connect any number of service accounts.
type ServiceAccountConfig struct {
	KeyVariableKey string `json:"key_variable_key"`
	// Scopes is the scope claim of the JWT-bearer assertion the broker signs
	// when minting an access token from the key.
	Scopes []string `json:"scopes"`
}

// IdentityProbe describes where the broker reads the remote account identity
// from after a successful code exchange: claims of the returned id_token, or
// a GET on a provider endpoint with the fresh access token.
type IdentityProbe struct {
	Source IdentityProbeSource `json:"source"`
	// Url is the endpoint to GET when Source is endpoint; unused for id_token.
	Url string `json:"url,omitempty"`
	// AccountIdPath / DisplayNamePath are dot-paths into the claims/response
	// (e.g. "email", "user.real_name").
	AccountIdPath   string `json:"account_id_path"`
	DisplayNamePath string `json:"display_name_path,omitempty"`
	// AccountIdSegment (token_response only) picks one segment, counted from
	// the end starting at 0, of the URL path in the AccountIdPath field.
	// nil uses the whole value.
	AccountIdSegment *int `json:"account_id_segment,omitempty"`
}

// IdentityProbeSource enumerates where identity claims come from.
type IdentityProbeSource string

const (
	IdentityProbeSourceIdToken  IdentityProbeSource = "id_token"
	IdentityProbeSourceEndpoint IdentityProbeSource = "endpoint"
	// IdentityProbeSourceTokenResponse reads the identity from the token
	// response's ProviderMetadata (the fields in TokenResponseFields), with
	// no extra call. AccountIdPath names a field; a URL-valued field yields
	// its path segment at AccountIdSegment (Salesforce's id
	// https://login.salesforce.com/id/<orgId>/<userId>: segment 1 is the org).
	IdentityProbeSourceTokenResponse IdentityProbeSource = "token_response"
)
