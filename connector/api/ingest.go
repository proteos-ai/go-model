package connectorapi

import "encoding/json"

// ConnectorIngestHandler names one of a custom connector's ingest handlers.
type ConnectorIngestHandler string

const (
	ConnectorIngestHandlerWebhook   ConnectorIngestHandler = "webhook"
	ConnectorIngestHandlerSync      ConnectorIngestHandler = "sync"
	ConnectorIngestHandlerInstalled ConnectorIngestHandler = "installed"
	ConnectorIngestHandlerRevoked   ConnectorIngestHandler = "revoked"
)

// InvokeConnectorIngestRequest is what connector-service hands an ingest
// handler of a custom connector
// (POST /functions/v1/connector-ingest/:slug/invoke); the guest SDK decodes it
// in fn.RegisterConnectorWebhook, RegisterConnectorSync,
// RegisterConnectorInstalled and RegisterConnectorRevoked.
type InvokeConnectorIngestRequest struct {
	Handler      ConnectorIngestHandler `json:"handler"`
	ConnectorKey string                 `json:"connector_key"`
	// WebhookUrl is the connector's public webhook address in this org.
	// What the vendor appends to it reaches the webhook handler as Path.
	WebhookUrl string `json:"webhook_url"`
	// Webhook is the vendor's request; set for the webhook handler only.
	Webhook *ConnectorWebhookRequest `json:"webhook,omitempty"`
	// Connection is the connection the call is for. For sync, installed and
	// revoked it carries its usable token. For the webhook handler it is the
	// connection the first segment of the request's path names
	// (<webhook url>/<connection id>), without a token, and absent when that
	// segment names no active connection of this connector in this org.
	Connection *ConnectionContext `json:"connection,omitempty"`
	// Cursor is what the sync handler returned last for this connection;
	// empty on the first call.
	Cursor string `json:"cursor,omitempty"`
}

// ConnectorWebhookRequest is the vendor's HTTP request as it arrived. Body is
// the raw bytes (base64 in JSON), so the handler can check a signature.
type ConnectorWebhookRequest struct {
	Method  string              `json:"method"`
	Path    string              `json:"path"`
	Query   map[string][]string `json:"query,omitempty"`
	Headers map[string][]string `json:"headers,omitempty"`
	Body    []byte              `json:"body,omitempty"`
}

// MaxIngestWebhookBodyBytes bounds a vendor's webhook request, like the
// pre-built webhooks.
const MaxIngestWebhookBodyBytes = 1 << 20

// InvokeConnectorIngestResponse is a handler's answer. connector-service
// publishes Events before it answers the vendor (webhook) or stores Cursor
// (sync). installed and revoked answer nothing.
type InvokeConnectorIngestResponse struct {
	// Status, ContentType and Body are the webhook handler's answer to the
	// vendor (a verification challenge wants its token echoed). Status 0
	// means 200; anything outside 200-599 is refused. No other header can be
	// set: the answer leaves from the platform's own API host.
	Status      int    `json:"status,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Body        []byte `json:"body,omitempty"`

	Events []ConnectorIngestEvent `json:"events,omitempty"`

	// Cursor and HasMore are the sync handler's: where the next call
	// continues, and whether more pages wait right now.
	Cursor  string `json:"cursor,omitempty"`
	HasMore bool   `json:"has_more,omitempty"`
}

// ConnectorIngestEvent is one connector event (kit.ConnectorEvent) a handler
// returns. A sync handler's events are its connection's, whatever they name.
// A webhook handler's event names its connection by ConnectionId, else by
// ExternalAccountId (the vendor's account id, for a vendor with one webhook
// per app). An event that names neither belongs to the connection the
// request's path named.
type ConnectorIngestEvent struct {
	ConnectionId      string `json:"connection_id,omitempty"`
	ExternalAccountId string `json:"external_account_id,omitempty"`
	RemoteEntity      string `json:"remote_entity"`
	RemoteId          string `json:"remote_id"`
	Action            string `json:"action,omitempty"`
	// IsSourceVerified: the webhook handler checked that the vendor sent the
	// request (a signature with a secret of this org). Sync events count as
	// verified whatever this says.
	IsSourceVerified bool            `json:"is_source_verified,omitempty"`
	Event            json.RawMessage `json:"event,omitempty"`
	Entity           json.RawMessage `json:"entity,omitempty"`
}
