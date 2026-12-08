package connectormodel

// IngestDeclaration is the inbound side of a CUSTOM connector: up to four
// handlers, each a function-service action of scope connector_ingest that
// only connector-service invokes. Their events are published as
// connector_event.received, like a pre-built connector's.
//
// A pre-built connector declares none: its ingest is Go code in the
// connector kit (kit.ConnectorWithIngest).
type IngestDeclaration struct {
	// WebhookActionSlug handles what the vendor sends to the connector's
	// webhook address. It gets the raw request and answers with an HTTP
	// response and the events to publish, each naming its connection.
	WebhookActionSlug string `json:"webhook_action_slug,omitempty"`
	// SyncActionSlug is called for each active connection once per
	// SyncPeriodMinutes, one page per call, with the stored cursor.
	SyncActionSlug string `json:"sync_action_slug,omitempty"`
	// InstalledActionSlug and RevokedActionSlug run when a connection
	// becomes active and when it is revoked (register and remove the
	// vendor's webhook, for instance).
	InstalledActionSlug string `json:"installed_action_slug,omitempty"`
	RevokedActionSlug   string `json:"revoked_action_slug,omitempty"`
	// SyncPeriodMinutes is how often a connection is synced. 0 means
	// DefaultIngestSyncPeriodMinutes; the minimum is
	// MinIngestSyncPeriodMinutes.
	SyncPeriodMinutes int `json:"sync_period_minutes,omitempty"`
}

const (
	DefaultIngestSyncPeriodMinutes = 60
	// MinIngestSyncPeriodMinutes is the HubSpot sweep's minimum too.
	MinIngestSyncPeriodMinutes = 10
	MaxIngestSyncPeriodMinutes = 7 * 24 * 60
)

// IsEmpty reports whether the declaration names no handler.
func (declaration *IngestDeclaration) IsEmpty() bool {
	return declaration == nil || (declaration.WebhookActionSlug == "" && declaration.SyncActionSlug == "" &&
		declaration.InstalledActionSlug == "" && declaration.RevokedActionSlug == "")
}

// EffectiveSyncPeriodMinutes resolves the sync period's default.
func (declaration IngestDeclaration) EffectiveSyncPeriodMinutes() int {
	if declaration.SyncPeriodMinutes <= 0 {
		return DefaultIngestSyncPeriodMinutes
	}
	return declaration.SyncPeriodMinutes
}
