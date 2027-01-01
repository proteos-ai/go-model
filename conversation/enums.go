package conversationmodel

// Channel is the platform medium a conversation lives on. It is a closed enum
// keyed on platform identity (the granularity users recognize and filter by —
// "Slack", "Email"), NOT on semantic category; deliberate decision 2026-07-02,
// matching the prevailing industry shape (Chatwoot channel_type, Intercom
// source.type). Multiple connectors may serve one channel (gmail and outlook
// both feed email). meeting/adhoc are connector-less time-bounded spoken media.
type Channel string

const (
	ChannelSlack    Channel = "slack"
	ChannelEmail    Channel = "email"
	ChannelLinkedin Channel = "linkedin"
	ChannelSms      Channel = "sms"
	// ChannelTeamsChat is Microsoft Teams CHAT (messaging). Where a provider
	// brand spans both a chat product and a meeting platform, the channel is
	// suffixed -chat / -meeting so the two media never collide (renamed from
	// "teams" 2026-07-12, before any Teams connector shipped).
	ChannelTeamsChat Channel = "teams-chat"
	ChannelTelegram  Channel = "telegram"
	ChannelWhatsapp  Channel = "whatsapp"
	// ChannelMeeting is the generic meeting fallback (connector-less recordings,
	// platforms classifyPlatform doesn't recognize). The *-meeting channels below
	// are the connector-backed meeting platforms the Ava meeting-bot family
	// serves; each meeting conversation is tagged with its platform, derived
	// from the meeting URL.
	ChannelMeeting      Channel = "meeting"
	ChannelZoomMeeting  Channel = "zoom-meeting"
	ChannelGoogleMeet   Channel = "google-meet"
	ChannelTeamsMeeting Channel = "teams-meeting"
	ChannelWebexMeeting Channel = "webex-meeting"
	ChannelAdhoc        Channel = "adhoc"
	// ChannelPhone is the telephony medium — PSTN voice calls. One channel for
	// every phone provider (twilio-phone, aircall, webhook-cti feed it side by
	// side, the email precedent); "phone" is the medium name users recognize,
	// not a brand, so the -chat/-meeting suffix rule does not apply. A call is
	// time-bounded spoken media: its conversation carries StartedAt/EndedAt and
	// its transcript turns arrive as messages post-call.
	ChannelPhone     Channel = "phone"
	ChannelInstagram Channel = "instagram"
	ChannelMessenger Channel = "messenger"
	// ChannelX is the platform formerly known as Twitter. One name across
	// Go/SDK/UI/DB per the ubiquitous-naming rule; Unipile's provider constant
	// TWITTER stays adapter-internal (documented deviation).
	ChannelX Channel = "x"
)

// IsKnownChannel reports whether the token is one of the platform channels
// (validation for user-supplied channel fields).
func IsKnownChannel(channel Channel) bool {
	switch channel {
	case ChannelSlack, ChannelEmail, ChannelLinkedin, ChannelSms, ChannelTeamsChat,
		ChannelTelegram, ChannelWhatsapp, ChannelMeeting, ChannelZoomMeeting,
		ChannelGoogleMeet, ChannelTeamsMeeting, ChannelWebexMeeting, ChannelAdhoc,
		ChannelPhone, ChannelInstagram, ChannelMessenger, ChannelX:
		return true
	}
	return false
}

// IsMeeting reports whether the channel is the meeting-bot family: the generic
// meeting fallback plus the platform-tagged *-meeting channels. Adhoc (uploaded
// recordings) is not a bot-served meeting channel.
func (channel Channel) IsMeeting() bool {
	switch channel {
	case ChannelMeeting, ChannelZoomMeeting, ChannelGoogleMeet,
		ChannelTeamsMeeting, ChannelWebexMeeting:
		return true
	}
	return false
}

// IsCall reports whether the channel is the telephony medium (phone calls).
func (channel Channel) IsCall() bool {
	return channel == ChannelPhone
}

// IsSpokenMedium reports whether the channel's messages are transcribed
// speech (meetings, uploaded recordings, phone calls) rather than typed text.
// It gates the spoken-media behaviors that IsMeeting used to proxy for —
// per-utterance ingest skips contact resolution (identities resolve ONCE at
// the end of the meeting/call), and clients render the transcript treatment.
// IsMeeting stays the narrower meeting-BOT-family predicate (bot lifecycle,
// meeting-platform classification) and must not be widened.
func (channel Channel) IsSpokenMedium() bool {
	return channel.IsMeeting() || channel.IsCall() || channel == ChannelAdhoc
}

// ConnectorKey identifies a concrete integration that produces and/or sends
// messages on a channel. A typed enum (not an open string — every connector is
// hand-coded, so the set is exactly the compiled-in connector packages; decision
// 2026-07-02). Runtime availability is decided by REGISTRY membership in the
// service (a key may exist here while the connector is not configured in an
// environment). Grows one value per shipped integration.
type ConnectorKey string

const (
	ConnectorKeySlack ConnectorKey = "slack"
	ConnectorKeyGmail ConnectorKey = "gmail"
	// ConnectorKeyOutlook is the Microsoft Graph mailbox connector — the second
	// native connector on the email channel, side by side with gmail.
	ConnectorKeyOutlook ConnectorKey = "outlook"
	// ConnectorKeyEcho is the in-repo stub connector used by tests/e2e to prove
	// the registry + ingestor seam without an external dependency.
	ConnectorKeyEcho ConnectorKey = "echo"
	// The unipile-* connectors are the six messaging systems served through the
	// Unipile aggregator — one key per messaging system (not one "unipile" key),
	// so each shows up as its own connector in the catalog and a future native
	// connector on the same channel (e.g. twilio-whatsapp) coexists cleanly.
	ConnectorKeyUnipileWhatsapp  ConnectorKey = "unipile-whatsapp"
	ConnectorKeyUnipileLinkedin  ConnectorKey = "unipile-linkedin"
	ConnectorKeyUnipileTelegram  ConnectorKey = "unipile-telegram"
	ConnectorKeyUnipileInstagram ConnectorKey = "unipile-instagram"
	ConnectorKeyUnipileMessenger ConnectorKey = "unipile-messenger"
	ConnectorKeyUnipileX         ConnectorKey = "unipile-x"
	// The Ava meeting-bot family (Recall.ai-backed; the vendor name stays
	// adapter-internal). adhoc-meeting is the org-level connection bots are
	// dispatched from by meeting URL (user, agent or workflow); the calendar
	// keys are per-user OAuth grants Ava auto-joins scheduled meetings through.
	// Keys are brand-neutral (no "ava"/"recall") so the product brand and the
	// vendor can each change without touching identifiers.
	ConnectorKeyAdhocMeeting             ConnectorKey = "adhoc-meeting"
	ConnectorKeyGoogleCalendarMeeting    ConnectorKey = "google-calendar-meeting"
	ConnectorKeyMicrosoftCalendarMeeting ConnectorKey = "microsoft-calendar-meeting"
	// The phone-channel connectors. twilio-phone is vendor-suffixed (the
	// unipile precedent: a vendor spanning channels gets one key per medium, so
	// a future twilio-sms coexists cleanly); aircall is log-only (calls happen
	// in Aircall's apps, we ingest lifecycle events + recordings); webhook-cti
	// is the provider-agnostic contract any phone system can POST call payloads
	// to (the Zendesk Talk-Partner-Edition shape).
	ConnectorKeyTwilioPhone ConnectorKey = "twilio-phone"
	ConnectorKeyAircall     ConnectorKey = "aircall"
	ConnectorKeyWebhookCti  ConnectorKey = "webhook-cti"
	// ConnectorKeySendgrid is the sending-PLATFORM email connector (Twilio
	// SendGrid): one connection = one sender identity (from address) on an
	// authenticated domain, receiving through Inbound Parse and reporting
	// delivery / engagement through the Event Webhook (the channel_event
	// ledger). Third native connector on the email channel, beside the two
	// mailbox connectors (gmail, outlook).
	ConnectorKeySendgrid ConnectorKey = "sendgrid"
	// ConnectorKeyMicrosoftTeams is the native Microsoft Teams bot connector
	// (Bot Framework) on the teams-chat channel. Vendor-prefixed so the key
	// never reads as the account "Teams" entity.
	ConnectorKeyMicrosoftTeams ConnectorKey = "microsoft-teams"
	// ConnectorKeyPlatformEmail is the platform mailbox (Ava's address): ONE
	// sending identity the deployment holds in its environment, and one
	// system-managed connection per org that carries no credentials. Platform
	// notifications originate through it and a user's mail to the address is
	// ingested into their org's connection. Brand-neutral like the meeting-bot
	// keys ("ava" is also that family's ingest namespace).
	ConnectorKeyPlatformEmail ConnectorKey = "platform-email"
)

// CallStatus is the telephony lifecycle of one phone call, carried in the
// call conversation's Metadata under "call_status" (a call is a conversation
// plus call facts — no dedicated table; the meeting precedent). Provider
// callbacks may arrive out of order, so writes go through the monotonic
// logic.ApplyCallStatus guard: the rank only moves forward and a terminal
// status never regresses.
type CallStatus string

const (
	CallStatusQueued     CallStatus = "queued"
	CallStatusRinging    CallStatus = "ringing"
	CallStatusInProgress CallStatus = "in_progress"
	CallStatusCompleted  CallStatus = "completed"
	CallStatusNoAnswer   CallStatus = "no_answer"
	CallStatusBusy       CallStatus = "busy"
	CallStatusFailed     CallStatus = "failed"
	CallStatusCanceled   CallStatus = "canceled"
)

// MachineDetection is who listens to an answered server-placed call to tell a
// person from an answering machine. A dialer queue names it for its parallel
// lines; it rides on the request that places the line.
type MachineDetection string

const (
	// MachineDetectionOff: nobody listens. Nothing is hung up by detection.
	MachineDetectionOff MachineDetection = "off"
	// MachineDetectionProvider: the phone provider listens beside the call
	// and reports its verdict a few seconds after the answer.
	MachineDetectionProvider MachineDetection = "provider"
	// MachineDetectionModel: a hosted voice model is sent the audio of
	// whoever answered, beside the call, and reports its verdict. The
	// provider's own detection is not asked for.
	MachineDetectionModel MachineDetection = "model"
)

// IsByProvider says whether the phone provider is to detect. "" is a caller
// that names no detection (a phone agent's call, an older dialer): the
// provider detects, as it did before there was a choice.
func (detection MachineDetection) IsByProvider() bool {
	return detection == "" || detection == MachineDetectionProvider
}

// IsTerminal reports whether the call reached a final state (the conversation
// flips to ended and EndedAt stamps when it does).
func (status CallStatus) IsTerminal() bool {
	switch status {
	case CallStatusCompleted, CallStatusNoAnswer, CallStatusBusy,
		CallStatusFailed, CallStatusCanceled:
		return true
	}
	return false
}

// ConversationBriefStatus is the lifecycle of a ConversationBrief: prepared
// (open: editable, and it stays open across every conversation held against
// it), discarded (closed by a human or agent; terminal). A brief is reached
// through what points to it (a task, a queue item, a calendar event, the
// calls that carry it), so nothing else ends it.
type ConversationBriefStatus string

const (
	ConversationBriefStatusPrepared  ConversationBriefStatus = "prepared"
	ConversationBriefStatusDiscarded ConversationBriefStatus = "discarded"
)

// ConnectorProvider says who operates the integration mechanics behind a
// connector: Proteos' own hand-coded integration against the provider's API
// (native), an account aggregated through Unipile's platform tenancy
// (unipile), or the Ava meeting-bot family (ava — Recall.ai-backed; the
// vendor stays adapter-internal). Computed on Connection reads from the
// connector, never stored; the UI groups the connector catalog by it.
type ConnectorProvider string

const (
	ConnectorProviderNative  ConnectorProvider = "native"
	ConnectorProviderUnipile ConnectorProvider = "unipile"
	ConnectorProviderAva     ConnectorProvider = "ava"
)

// MessageDirection distinguishes what a participant sent to us (inbound) from
// what the platform sent out through a connector (outbound). The dispatcher's
// loop-safety keys on this: only inbound messages are bridged to agents.
type MessageDirection string

const (
	MessageDirectionInbound  MessageDirection = "inbound"
	MessageDirectionOutbound MessageDirection = "outbound"
)

// MessageStatus is the delivery state of a Message. Inbound messages are
// `received` on arrival; outbound messages start `pending` and flip to `sent`
// or `failed` after the connector Send (published as message.updated).
// `draft` is the human-review holding state for agent-prepared outbound
// messages: nothing reaches the connector until a human sends it
// (draft→pending→sent/failed) or rejects it (draft→rejected, terminal).
// Draft edits keep status=draft; every transition publishes message.updated.
type MessageStatus string

const (
	MessageStatusReceived MessageStatus = "received"
	MessageStatusPending  MessageStatus = "pending"
	MessageStatusSent     MessageStatus = "sent"
	MessageStatusFailed   MessageStatus = "failed"
	MessageStatusDraft    MessageStatus = "draft"
	MessageStatusRejected MessageStatus = "rejected"
)

// ConnectionScope says who a connection belongs to: an org-wide integration
// (a Slack workspace, a shared mailbox) or a single user's grant (their personal
// Gmail). scope=user connections carry `owner` (a UserRef); scope=org ones are
// open to the org through an org:<orgId> share row written at create.
type ConnectionScope string

const (
	ConnectionScopeOrg  ConnectionScope = "org"
	ConnectionScopeUser ConnectionScope = "user"
)

// ConnectionStatus is the lifecycle of an integration instance: created but not
// yet installed (pending), healthy (active), failing (error), or de-authorized
// by the external side (revoked).
type ConnectionStatus string

const (
	ConnectionStatusPending ConnectionStatus = "pending"
	ConnectionStatusActive  ConnectionStatus = "active"
	ConnectionStatusError   ConnectionStatus = "error"
	ConnectionStatusRevoked ConnectionStatus = "revoked"
)

// ConnectionSyncStatus is the lifecycle of a historical backfill ("sync all")
// on an email connection, carried as the string `sync_status` key in
// Connection.Settings — no dedicated column. An absent key reads as `none`:
// the connection has never been synced, and nothing is pending. `in_progress`
// is claimed synchronously before the trigger request returns, so clients
// render "Syncing…" across reloads and users without owning the request.
type ConnectionSyncStatus string

const (
	ConnectionSyncStatusNone       ConnectionSyncStatus = "none"
	ConnectionSyncStatusInProgress ConnectionSyncStatus = "in_progress"
	ConnectionSyncStatusDone       ConnectionSyncStatus = "done"
	ConnectionSyncStatusFailed     ConnectionSyncStatus = "failed"
)

// ConnectionSyncRange is how far back a historical backfill reaches, chosen by
// the user at trigger time. `all` means the entire mailbox history.
type ConnectionSyncRange string

const (
	ConnectionSyncRange30d  ConnectionSyncRange = "30d"
	ConnectionSyncRange90d  ConnectionSyncRange = "90d"
	ConnectionSyncRange365d ConnectionSyncRange = "365d"
	ConnectionSyncRangeAll  ConnectionSyncRange = "all"
)

// ConversationStatus is the lifecycle of a conversation. `ended` carries real
// semantics for time-bounded media (a meeting that finished); `archived` is a
// user-facing tidy-up state. `draft` marks a conversation minted BY a draft
// message (originate-mode drafting) — hidden from the hub list by default and
// flipped to active by the first successful draft send (or by inbound arrival
// via the conversation upsert).
type ConversationStatus string

const (
	ConversationStatusActive   ConversationStatus = "active"
	ConversationStatusEnded    ConversationStatus = "ended"
	ConversationStatusArchived ConversationStatus = "archived"
	ConversationStatusDraft    ConversationStatus = "draft"
)

// ConversationSummaryStatus is the lifecycle of a conversation's generated
// markdown summary. `none` is the resting default: no summary exists and none is
// being produced — the state of every conversation that is not a
// transcript-backed meeting, so it must not read like something is pending.
// `processing` is claimed for the duration of one generation run (automatic at
// transcript attach, or a manual regenerate) and released to `completed` /
// `failed` when it lands, so clients render "Summarizing…" across reloads, tabs
// and users without owning the request.
type ConversationSummaryStatus string

const (
	ConversationSummaryStatusNone       ConversationSummaryStatus = "none"
	ConversationSummaryStatusProcessing ConversationSummaryStatus = "processing"
	ConversationSummaryStatusCompleted  ConversationSummaryStatus = "completed"
	ConversationSummaryStatusFailed     ConversationSummaryStatus = "failed"
)

// TranscriptionStatus is the batch-transcription lifecycle. v1 transcribes
// synchronously inside the request, so rows move pending→processing→completed/
// failed within one call; the async (callback) path reuses the same states.
type TranscriptionStatus string

const (
	TranscriptionStatusPending    TranscriptionStatus = "pending"
	TranscriptionStatusProcessing TranscriptionStatus = "processing"
	TranscriptionStatusCompleted  TranscriptionStatus = "completed"
	TranscriptionStatusFailed     TranscriptionStatus = "failed"
)

// TranscriptionReviewStatus is the post-transcription review lifecycle — the
// glossary-aware LLM pass that hunts mistranscribed terms between transcript
// completion and conversation/summary use. `open` = not yet reviewed;
// `processing` = one run claimed (review_started_at bounds the claim);
// `feedback_pending` = proposed mistranscribed terms await human resolution;
// `completed` = zero findings or all findings resolved; `failed` = the pass
// errored (the transcript stays usable).
type TranscriptionReviewStatus string

const (
	TranscriptionReviewStatusOpen            TranscriptionReviewStatus = "open"
	TranscriptionReviewStatusProcessing      TranscriptionReviewStatus = "processing"
	TranscriptionReviewStatusFeedbackPending TranscriptionReviewStatus = "feedback_pending"
	TranscriptionReviewStatusCompleted       TranscriptionReviewStatus = "completed"
	TranscriptionReviewStatusFailed          TranscriptionReviewStatus = "failed"
)

// MistranscribedTermStatus is a review finding's lifecycle. `auto_replaced` =
// both confidences cleared the threshold and the fix was applied without a
// human; `proposed` = awaiting human resolution; `accepted`/`rejected` =
// resolved. Resolved and auto-replaced rows persist as the learning corpus.
type MistranscribedTermStatus string

const (
	MistranscribedTermStatusAutoReplaced MistranscribedTermStatus = "auto_replaced"
	MistranscribedTermStatusProposed     MistranscribedTermStatus = "proposed"
	MistranscribedTermStatusAccepted     MistranscribedTermStatus = "accepted"
	MistranscribedTermStatusRejected     MistranscribedTermStatus = "rejected"
)

// MistranscriptionSuggestionSource says where a suggested replacement came
// from: a matched org glossary term, or the model's own judgement.
type MistranscriptionSuggestionSource string

const (
	MistranscriptionSuggestionSourceGlossary MistranscriptionSuggestionSource = "glossary"
	MistranscriptionSuggestionSourceModel    MistranscriptionSuggestionSource = "model"
)

// AgentListenerTriggerType says when a listener fires for an inbound message:
// on every message (always), only when the connection's bot user is mentioned
// (mention), only in a specific external channel (channel), or when the text
// matches configured phrases (keyword).
type AgentListenerTriggerType string

const (
	TriggerTypeAlways  AgentListenerTriggerType = "always"
	TriggerTypeMention AgentListenerTriggerType = "mention"
	// Deprecated: channel matching is superseded by room scoping
	// (AgentListener.RoomId), which composes with any trigger type. Kept
	// matching for existing listeners; hidden for new ones in the UI/MCP.
	TriggerTypeChannel AgentListenerTriggerType = "channel"
	TriggerTypeKeyword AgentListenerTriggerType = "keyword"
)

// AgentListenerAcknowledgementType says how the dispatcher immediately
// acknowledges a triggering message once the agent turn is queued: not at all
// (none, the default — empty mirrors wake-phrase-empty-is-off), by placing an
// emoji reaction on the message (reaction — only on connections that support
// reactions), or by posting a short configurable text (message).
type AgentListenerAcknowledgementType string

const (
	AcknowledgementTypeNone     AgentListenerAcknowledgementType = ""
	AcknowledgementTypeReaction AgentListenerAcknowledgementType = "reaction"
	AcknowledgementTypeMessage  AgentListenerAcknowledgementType = "message"
)

// AgentListenerActingUserMode says where the dispatcher takes its acting user
// from when driving the agent: 'defined' (the listener's stored acting_user —
// the historic behavior, and the zero-value default so pre-mode rows and stale
// cache entries keep working) or 'inferred' (the triggering message sender's
// resolved platform user, with the stored acting_user as OPTIONAL fallback —
// no platform user and no fallback ⇒ the dispatch is skipped).
type AgentListenerActingUserMode string

const (
	ActingUserModeDefined  AgentListenerActingUserMode = "defined"
	ActingUserModeInferred AgentListenerActingUserMode = "inferred"
)

// RecipientKind discriminates the send-time Recipient VO: the target is a
// person's contact address or a venue (room).
type RecipientKind string

const (
	RecipientKindContactAddress RecipientKind = "contact-address"
	RecipientKindRoom           RecipientKind = "room"
)

// RecipientRole is how a MessageRecipient was addressed on a message: a primary
// recipient (to), a carbon copy (cc), or a blind carbon copy (bcc). Only email
// distinguishes the three; other channels use `to`. Bcc is only known for
// outbound messages the platform itself sent.
type RecipientRole string

const (
	RecipientRoleTo  RecipientRole = "to"
	RecipientRoleCc  RecipientRole = "cc"
	RecipientRoleBcc RecipientRole = "bcc"
)

// ContactAddressKind is the identifier NAMESPACE of a contact address — not a
// channel: email and phone span channels (an email address is reachable from
// any email connection; a phone number serves sms AND whatsapp), while
// slack/messenger are provider namespaces whose ids only mean something inside
// a provider tenant (see ContactAddress.Scope). whatsapp exists only for
// non-phone JIDs (e.g. @lid) — standard WhatsApp JIDs canonicalize to phone.
type ContactAddressKind string

const (
	ContactAddressKindEmail ContactAddressKind = "email"
	ContactAddressKindPhone ContactAddressKind = "phone"
	ContactAddressKindSlack ContactAddressKind = "slack"
	// ContactAddressKindTeams is a Microsoft Teams user's Entra object id
	// (aadObjectId), scoped to the Microsoft tenant like slack is to its
	// workspace.
	ContactAddressKindTeams ContactAddressKind = "teams"
	// ContactAddressKindLinkedinId is LinkedIn's stable profile id (ACoAA… on a
	// classic account, ACwAA… on Sales Navigator, AE… on Recruiter — Unipile
	// relays it as provider_id): the key connectors mint and the ONLY form
	// invitations and chats accept. Verbatim, case-sensitive.
	ContactAddressKindLinkedinId ContactAddressKind = "linkedin_id"
	// ContactAddressKindLinkedinPublicIdentifier is the `/in/<slug>` of a
	// profile URL (LinkedIn's publicIdentifier): what humans and records hold,
	// user-changeable, lowercased. Useless for sending on its own — a
	// profile_lookup act bridges it to the profile id.
	ContactAddressKindLinkedinPublicIdentifier ContactAddressKind = "linkedin_public_identifier"
	// ContactAddressKindLinkedin is the LEGACY alias of linkedin_id: rows written
	// before the LinkedIn kind split. Read-side only — repositories report such
	// rows as linkedin_id and nothing writes the alias again. Remove once the
	// data migration has run.
	ContactAddressKindLinkedin  ContactAddressKind = "linkedin"
	ContactAddressKindTelegram  ContactAddressKind = "telegram"
	ContactAddressKindInstagram ContactAddressKind = "instagram"
	ContactAddressKindMessenger ContactAddressKind = "messenger"
	ContactAddressKindX         ContactAddressKind = "x"
	ContactAddressKindWhatsapp  ContactAddressKind = "whatsapp"
)

// Canonical maps a legacy alias onto the kind it now means (`linkedin` →
// `linkedin_id`); every other kind is itself. Applied wherever a stored kind
// enters the domain (repository row mappers, stored filter configs).
func (kind ContactAddressKind) Canonical() ContactAddressKind {
	if kind == ContactAddressKindLinkedin {
		return ContactAddressKindLinkedinId
	}
	return kind
}

// LegacyContactAddressKinds lists the alias kinds a canonical kind's rows may
// still be stored under — the read-side probe set a repository ORs into a
// lookup by key. nil when the kind has no aliases.
func LegacyContactAddressKinds(kind ContactAddressKind) []ContactAddressKind {
	if kind == ContactAddressKindLinkedinId {
		return []ContactAddressKind{ContactAddressKindLinkedin}
	}
	return nil
}

// ContactAddressSource records how a contact address row was established:
// provider directory sweep (sync), derived from ingested messages (ingest),
// attached by a user via the API (manual), repointed during a contact merge
// (merge), or copied from a business record's contact-address attributes
// (record — the row the record binding contributed, and the only kind the
// binding may detach again when the record drops the value). Provenance only
// — it drives no prune or lifecycle (addresses are permanent identity).
type ContactAddressSource string

const (
	ContactAddressSourceSync   ContactAddressSource = "sync"
	ContactAddressSourceIngest ContactAddressSource = "ingest"
	ContactAddressSourceManual ContactAddressSource = "manual"
	ContactAddressSourceMerge  ContactAddressSource = "merge"
	ContactAddressSourceRecord ContactAddressSource = "record"
)

// ContactSource records how a contact row was minted — the same provenance
// axis (and value set) as ContactAddressSource, so the mint path stays
// visible: a provider directory sweep (sync), derived from corresponded
// messages (ingest — we actually talked), created by a user via the API
// (manual), as the surviving side of a merge (merge), or minted from a
// business record's contact-address attributes (record). Provenance only;
// sync/ingest/record + no manual edits = the "thin" contact that deterministic
// auto-merge may fold away (a record-minted contact owns nothing the record
// does not still hold).
type ContactSource string

const (
	ContactSourceSync   ContactSource = "sync"
	ContactSourceIngest ContactSource = "ingest"
	ContactSourceManual ContactSource = "manual"
	ContactSourceMerge  ContactSource = "merge"
	ContactSourceRecord ContactSource = "record"
)

// ContactRecordLinkSource records how a contact ↔ record edge came to be: a
// user's explicit link (manual — POST /contact-record-links), or the binding
// conversation-service maintains from the record's contact-address attributes
// (record — exactly ONE per record, repointed and refreshed as the record's
// addresses change, never unlinked by hand).
type ContactRecordLinkSource string

const (
	ContactRecordLinkSourceManual ContactRecordLinkSource = "manual"
	ContactRecordLinkSourceRecord ContactRecordLinkSource = "record"
)

// RecordDuplicatePolicy is an entity's contact_binding.duplicate_policy: what
// happens when a record's contact-address values resolve to a contact that
// ANOTHER record of the same entity is already linked to. reject fails the
// write (409 record_duplicate); flag accepts it and raises a record_duplicate
// for review. data-service owns the setting; conversation-service applies the
// value each observation carries.
type RecordDuplicatePolicy string

const (
	RecordDuplicatePolicyReject RecordDuplicatePolicy = "reject"
	RecordDuplicatePolicyFlag   RecordDuplicatePolicy = "flag"
)

// IsValid reports whether the policy is a known value.
func (policy RecordDuplicatePolicy) IsValid() bool {
	return policy == RecordDuplicatePolicyReject || policy == RecordDuplicatePolicyFlag
}

// ContactRecordLinkOutcome is what a record-binding resolution did for one
// record: minted a new contact and linked it (created), linked or re-linked an
// existing contact (bound), removed the binding because the record carries no
// address (unbound), refused because of a same-entity duplicate under the
// reject policy (rejected), or could not complete (failed — see error_code).
type ContactRecordLinkOutcome string

const (
	ContactRecordLinkOutcomeCreated  ContactRecordLinkOutcome = "created"
	ContactRecordLinkOutcomeBound    ContactRecordLinkOutcome = "bound"
	ContactRecordLinkOutcomeUnbound  ContactRecordLinkOutcome = "unbound"
	ContactRecordLinkOutcomeRejected ContactRecordLinkOutcome = "rejected"
	ContactRecordLinkOutcomeFailed   ContactRecordLinkOutcome = "failed"
)

// ContactStatus is the lifecycle of a contact. merged rows are tombstones
// redirecting to the winner via merged_into_contact_id; erased rows are GDPR
// tombstones (PII blanked, id retained). Blocking is NOT a status — it is the
// orthogonal IsBlocked flag (a blocked contact stays active in the directory).
type ContactStatus string

const (
	ContactStatusActive   ContactStatus = "active"
	ContactStatusMerged   ContactStatus = "merged"
	ContactStatusArchived ContactStatus = "archived"
	ContactStatusErased   ContactStatus = "erased"
)

// ConsentStatus is the denormalized subject-consent state derived from the
// opt_in/opt_out permission events (the subject's axis only — our own blocks
// live on the orthogonal IsBlocked flag). unknown = never captured; consent is
// an opt-out gate, so unknown addresses stay contactable.
type ConsentStatus string

const (
	ConsentStatusUnknown  ConsentStatus = "unknown"
	ConsentStatusOptedIn  ConsentStatus = "opted_in"
	ConsentStatusOptedOut ConsentStatus = "opted_out"
)

// PermissionEventType is what a permission-ledger event did: the subject's
// consent axis (opt_in/opt_out — projects onto ConsentStatus) or our own
// suppression axis (block/unblock — projects onto IsBlocked). The axes are
// deliberately orthogonal: an opt_in never clears a block.
type PermissionEventType string

const (
	PermissionEventOptIn   PermissionEventType = "opt_in"
	PermissionEventOptOut  PermissionEventType = "opt_out"
	PermissionEventBlock   PermissionEventType = "block"
	PermissionEventUnblock PermissionEventType = "unblock"
	// PermissionEventOptInRequested: a double opt-in was asked for one
	// address and one purpose and is waiting to be confirmed. It changes no
	// consent; the opt_in written on confirmation does.
	PermissionEventOptInRequested PermissionEventType = "opt_in_requested"
)

// Purpose is why a message is sent — the unit a person consents to. A fixed
// set: values may be added, never removed. On a permission event, an empty
// purpose means all purposes.
type Purpose string

const (
	// PurposeTransactional: login codes, password resets, invoices, order and
	// booking confirmations. Cannot be opted out; only blocks and erasure stop
	// it.
	PurposeTransactional Purpose = "transactional"
	// PurposeService: onboarding, usage tips, release notes for what the
	// person uses, satisfaction surveys.
	PurposeService Purpose = "service"
	// PurposeSales: 1:1 prospecting and sequences.
	PurposeSales Purpose = "sales"
	// PurposeMarketing: offers, launches, events and webinars.
	PurposeMarketing Purpose = "marketing"
	// PurposeNewsletter: the recurring newsletter.
	PurposeNewsletter Purpose = "newsletter"
)

// Purposes lists every purpose in display order.
var Purposes = []Purpose{PurposeTransactional, PurposeService, PurposeSales,
	PurposeMarketing, PurposeNewsletter}

// PermissionEventSource records where a permission event came from. import is
// special-cased in derivation: an imported opt_in never overrides an existing
// opt_out (imports cannot prove recency).
type PermissionEventSource string

const (
	PermissionEventSourceManual    PermissionEventSource = "manual"
	PermissionEventSourceImport    PermissionEventSource = "import"
	PermissionEventSourceLinkClick PermissionEventSource = "link_click"
	// PermissionEventSourceProvider: the sending platform observed the act —
	// an unsubscribe through the provider's own link, a spam-button
	// complaint relayed by the mailbox provider, a hard bounce. link_click
	// stays for OUR unsubscribe links.
	PermissionEventSourceProvider PermissionEventSource = "provider"
	PermissionEventSourceReply    PermissionEventSource = "reply"
	PermissionEventSourceApi      PermissionEventSource = "api"
	PermissionEventSourceSystem   PermissionEventSource = "system"
)

// MergeProposalStatus is the review-queue lifecycle of a duplicate-contact
// proposal. All non-proposed states are terminal; superseded means one side
// was merged or erased through another path before review.
type MergeProposalStatus string

const (
	MergeProposalStatusProposed   MergeProposalStatus = "proposed"
	MergeProposalStatusApproved   MergeProposalStatus = "approved"
	MergeProposalStatusRejected   MergeProposalStatus = "rejected"
	MergeProposalStatusSuperseded MergeProposalStatus = "superseded"
)

// MergeInitiator says HOW a merge fired — deterministic business logic
// (system), an LLM adjudication (agent), or a human decision (user). WHO wrote
// the row is the standard created_by audit field, a separate axis.
type MergeInitiator string

const (
	MergeInitiatorSystem MergeInitiator = "system"
	MergeInitiatorAgent  MergeInitiator = "agent"
	MergeInitiatorUser   MergeInitiator = "user"
)

// ErasureRequestStatus is the GDPR erasure-request lifecycle: captured and
// awaiting the scrub runner (requested) or fully scrubbed (completed).
type ErasureRequestStatus string

const (
	ErasureRequestStatusRequested ErasureRequestStatus = "requested"
	ErasureRequestStatusCompleted ErasureRequestStatus = "completed"
)

// RoomSource records how a room directory row was populated — the venue half
// of the directory (separate entity-scoped type, same prune semantics as the
// old participant sweep): a provider directory sweep (sync — prunable when the
// provider stops returning it) or minted at ingest for a channel the sweep
// hasn't seen yet (ingest — survives pruning until the sweep confirms it, then
// flips to sync).
type RoomSource string

const (
	RoomSourceSync   RoomSource = "sync"
	RoomSourceIngest RoomSource = "ingest"
)

// ConversationFilterType discriminates a conversation filter's matching rule —
// the tagged-union key for ConversationFilterConfig (see
// conversation-filter-config.go). Ordered here by evaluation specificity:
// address (one exact person-address) beats domain (a whole email domain) beats
// title_keyword (subject/title content) beats role_based/automated (email
// heuristics) beats self_originated/internal_participant (origin/audience
// classifications) beats internal_conversations (the all-participants-internal
// classification) beats all (unconditional). A rule is enforced at every stage
// whose facts can compute it: the ingest evaluator AND, for meeting calendar
// connections, the pre-join gate that decides whether a bot is scheduled at
// all (see logic.EvaluateMeetingJoin).
type ConversationFilterType string

const (
	FilterTypeAddress               ConversationFilterType = "address"
	FilterTypeDomain                ConversationFilterType = "domain"
	FilterTypeTitleKeyword          ConversationFilterType = "title_keyword"
	FilterTypeRoleBased             ConversationFilterType = "role_based"
	FilterTypeAutomated             ConversationFilterType = "automated"
	FilterTypeSelfOriginated        ConversationFilterType = "self_originated"
	FilterTypeInternalParticipant   ConversationFilterType = "internal_participant"
	FilterTypeInternalConversations ConversationFilterType = "internal_conversations"
	FilterTypeAll                   ConversationFilterType = "all"
)

// ConversationFilterAction says what a matching filter does to the inbound
// message: block drops it at ingest (never persisted, no contact minted),
// allow exempts it — within a specificity class and scope, allow beats block,
// so an allow rule punches a hole through a broader block (block domain X,
// allow alice@X). internal_conversations rows are always block (an "allow
// internal" rule is meaningless — internal exclusion is already the most
// general class an address/domain allow overrides).
type ConversationFilterAction string

const (
	FilterActionBlock ConversationFilterAction = "block"
	FilterActionAllow ConversationFilterAction = "allow"
	// FilterActionRestrict and FilterActionShare keep the message like allow
	// (they rank as allow in the class walk) and additionally decide who may
	// see the thread the message CREATES: `restrict` writes only the rule's
	// principals (the thread inherits nothing from its connection or parent),
	// `share` adds the rule's principals on top of the inherited rows. Applied
	// once, at thread creation; a later match on an existing thread changes
	// nothing.
	FilterActionRestrict ConversationFilterAction = "restrict"
	FilterActionShare    ConversationFilterAction = "share"
)

// FilterMatchOn says which side of the message an address/domain filter tests:
// the sender only (the default — HubSpot-style ingest suppression), or any
// participant (sender OR any To/Cc recipient — the EAC/Attio matching model,
// for "never ingest anything this address is on").
type FilterMatchOn string

const (
	FilterMatchOnSender         FilterMatchOn = "sender"
	FilterMatchOnAnyParticipant FilterMatchOn = "any_participant"
)

// AutomatedSignal names one detectable class of machine-generated email for
// the automated filter type — all are deterministic header signals (RFC 3834
// and industry practice) read from NormalizedInboundMessage.Headers:
// auto_submitted (Auto-Submitted present and not "no": auto-replies,
// out-of-office), bulk (Precedence: bulk/junk/list), mailing_list (List-Id or
// List-Unsubscribe present), bounce (empty Return-Path <> or a
// MAILER-DAEMON/postmaster sender: DSNs), auto_response_suppress (Microsoft's
// X-Auto-Response-Suppress: OOO/read receipts/delivery reports).
type AutomatedSignal string

const (
	AutomatedSignalAutoSubmitted        AutomatedSignal = "auto_submitted"
	AutomatedSignalBulk                 AutomatedSignal = "bulk"
	AutomatedSignalMailingList          AutomatedSignal = "mailing_list"
	AutomatedSignalBounce               AutomatedSignal = "bounce"
	AutomatedSignalAutoResponseSuppress AutomatedSignal = "auto_response_suppress"
)

// ContactGroupSource guards assignment authority on Contact.GroupKey: manual
// assignments are authoritative and tone synthesis never touches them; model
// assignments may be reassigned by a later synthesis run. Empty = unassigned.
type ContactGroupSource string

const (
	ContactGroupSourceManual ContactGroupSource = "manual"
	ContactGroupSourceModel  ContactGroupSource = "model"
)

// ToneProfileSetupStatus is the whole-user synthesis lifecycle on the setup
// row. processing is a claim (one run at a time per user); started_at bounds
// it so a crashed run cannot wedge the row.
type ToneProfileSetupStatus string

const (
	ToneProfileSetupStatusEmpty      ToneProfileSetupStatus = "empty"
	ToneProfileSetupStatusProcessing ToneProfileSetupStatus = "processing"
	ToneProfileSetupStatusReady      ToneProfileSetupStatus = "ready"
)

// ToneProfileScope names a tone profile's tier. Derived from which scope
// columns are set — never stored. Most specific wins at read time:
// contact > group > channel > user.
type ToneProfileScope string

const (
	ToneProfileScopeUser    ToneProfileScope = "user"
	ToneProfileScopeChannel ToneProfileScope = "channel"
	ToneProfileScopeGroup   ToneProfileScope = "group"
	ToneProfileScopeContact ToneProfileScope = "contact"
)

// ToneProfileSource guards write authority on a tone profile row: manual rows
// are authored by a human and are authoritative — synthesis never overwrites or
// deletes them, and deleting the user's setup (the AI opt-in) leaves them
// standing. model rows are the synthesis sweep's output and it owns them
// outright. Distinct from ContactGroupSource, which happens to share the
// vocabulary but guards a different column on a different aggregate.
type ToneProfileSource string

const (
	ToneProfileSourceManual ToneProfileSource = "manual"
	ToneProfileSourceModel  ToneProfileSource = "model"
)

// SendingRuleType discriminates a sending rule's constraint — the tagged-union
// key for SendingRuleConfig (see sending-rule-config.go): window (WHEN sending
// is allowed, recipient-local weekday ranges), limit (HOW MUCH one connection
// may send per rolling period), frequency_cap (HOW OFTEN one contact may be
// contacted per rolling period).
type SendingRuleType string

const (
	SendingRuleTypeWindow       SendingRuleType = "window"
	SendingRuleTypeLimit        SendingRuleType = "limit"
	SendingRuleTypeFrequencyCap SendingRuleType = "frequency_cap"
	// SendingRuleTypeWarmup is a limit whose max_count RAMPS day by day from a
	// start date (domain / sender-reputation warmup on a sending platform —
	// the provider's own warmup only exists for dedicated IPs). Evaluated
	// exactly like a limit with the day's effective max.
	SendingRuleTypeWarmup SendingRuleType = "warmup"
)

// SendingPeriod is the ROLLING lookback a limit or frequency cap counts over
// ("last 24 hours from now"), never a calendar day — no midnight burst and no
// timezone decision; the `rolling_` prefix leaves room for calendar variants.
type SendingPeriod string

const (
	SendingPeriodRolling24h SendingPeriod = "rolling_24h"
	SendingPeriodRolling7d  SendingPeriod = "rolling_7d"
	SendingPeriodRolling30d SendingPeriod = "rolling_30d"
)

// ChannelActionType names ONE kind of act performed through a channel
// connection — the shared vocabulary of three consumers: a sending limit's
// `action` (what it counts), a channel_action row's `action_type` (what was
// performed) and the eligibility evaluator (what is about to be performed).
// message is the plain send — valid on a limit, NEVER on a channel_action row
// (a send is a Message, not an action); every other token is a channel_action
// type. Not in this enum on purpose: reaction — an emoji on a stored message is
// a toggled edge (see MessageReaction), not a performed act.
type ChannelActionType string

const (
	ChannelActionTypeMessage      ChannelActionType = "message"
	ChannelActionTypeInvitation   ChannelActionType = "invitation"
	ChannelActionTypeInmail       ChannelActionType = "inmail"
	ChannelActionTypeProfileVisit ChannelActionType = "profile_visit"
	// ChannelActionTypeProfileLookup is the SILENT twin of profile_visit: one
	// provider profile read the viewee is never notified of, performed to learn
	// a person's full provider identity (LinkedIn: profile id + public
	// identifier). It counts against the same ledger and limit rules as every
	// other act; the platform performs it on the caller's behalf when an act or
	// a send targets a public identifier — never on its own initiative.
	// Metadata: provider_id, public_identifier, name, is_found (false = the
	// provider knows no such profile; still a performed act).
	ChannelActionTypeProfileLookup ChannelActionType = "profile_lookup"
)

// IsChannelActionRowType reports whether the type names an act that is
// recorded as a channel_action row (everything but the plain message send).
func (actionType ChannelActionType) IsChannelActionRowType() bool {
	switch actionType {
	case ChannelActionTypeInvitation, ChannelActionTypeInmail, ChannelActionTypeProfileVisit, ChannelActionTypeProfileLookup:
		return true
	}
	return false
}

// ChannelActionStatus is the ledger lifecycle of one channel_action row.
// Execution: pending (row minted, provider not yet called) → performed |
// failed. Outcome (invitations only): performed → accepted | declined |
// withdrawn | expired; an INBOUND received invitation starts pending and ends
// accepted | declined | expired.
type ChannelActionStatus string

const (
	ChannelActionStatusPending   ChannelActionStatus = "pending"
	ChannelActionStatusPerformed ChannelActionStatus = "performed"
	ChannelActionStatusFailed    ChannelActionStatus = "failed"
	ChannelActionStatusAccepted  ChannelActionStatus = "accepted"
	ChannelActionStatusDeclined  ChannelActionStatus = "declined"
	ChannelActionStatusWithdrawn ChannelActionStatus = "withdrawn"
	ChannelActionStatusExpired   ChannelActionStatus = "expired"
)

// IsOpen reports whether the act may still change status provider-side (a
// sent invitation awaiting an answer, a received one awaiting ours).
func (status ChannelActionStatus) IsOpen() bool {
	return status == ChannelActionStatusPending || status == ChannelActionStatusPerformed
}

// ChannelActionResponse is our answer to an INBOUND channel action (a received
// invitation).
type ChannelActionResponse string

const (
	ChannelActionResponseAccept  ChannelActionResponse = "accept"
	ChannelActionResponseDecline ChannelActionResponse = "decline"
)

// ChannelActionTargetKind says what an action type acts on: a contact address
// (a person reachable on the channel — invitation, profile_visit, inmail) or
// an external object we do not store (a post, a comment — future types).
type ChannelActionTargetKind string

const (
	ChannelActionTargetContactAddress ChannelActionTargetKind = "contact-address"
	ChannelActionTargetExternal       ChannelActionTargetKind = "external"
)

// Weekday names a day of the week in a sending window (lowercase English,
// Monday first — the ISO week).
type Weekday string

const (
	WeekdayMonday    Weekday = "monday"
	WeekdayTuesday   Weekday = "tuesday"
	WeekdayWednesday Weekday = "wednesday"
	WeekdayThursday  Weekday = "thursday"
	WeekdayFriday    Weekday = "friday"
	WeekdaySaturday  Weekday = "saturday"
	WeekdaySunday    Weekday = "sunday"
)

// ChannelEventType names ONE provider-observed occurrence about an outbound
// message on a sending platform (the channel_event ledger): the delivery
// lifecycle (processed → delivered | deferred | bounced | dropped) and the
// engagement signals (opened, clicked, spam_reported, unsubscribed,
// resubscribed). Past-tense verbs like MessageStatus; provider vocabularies
// (SendGrid "spamreport", "group_unsubscribe") map onto these inside the
// adapter and never leak out.
type ChannelEventType string

const (
	ChannelEventTypeProcessed    ChannelEventType = "processed"
	ChannelEventTypeDelivered    ChannelEventType = "delivered"
	ChannelEventTypeDeferred     ChannelEventType = "deferred"
	ChannelEventTypeBounced      ChannelEventType = "bounced"
	ChannelEventTypeDropped      ChannelEventType = "dropped"
	ChannelEventTypeOpened       ChannelEventType = "opened"
	ChannelEventTypeClicked      ChannelEventType = "clicked"
	ChannelEventTypeSpamReported ChannelEventType = "spam_reported"
	ChannelEventTypeUnsubscribed ChannelEventType = "unsubscribed"
	ChannelEventTypeResubscribed ChannelEventType = "resubscribed"
)

// IsKnownChannelEventType reports whether the token is one of the ledger's
// event types (validation at ingest and on the list filter).
func IsKnownChannelEventType(eventType ChannelEventType) bool {
	switch eventType {
	case ChannelEventTypeProcessed, ChannelEventTypeDelivered, ChannelEventTypeDeferred,
		ChannelEventTypeBounced, ChannelEventTypeDropped, ChannelEventTypeOpened,
		ChannelEventTypeClicked, ChannelEventTypeSpamReported, ChannelEventTypeUnsubscribed,
		ChannelEventTypeResubscribed:
		return true
	}
	return false
}

// BounceKind splits a bounced event: hard (permanent — the address is gone,
// suppress it) vs soft (the receiving server refused THIS attempt — a full
// mailbox, a policy block; never a permission signal).
type BounceKind string

const (
	BounceKindHard BounceKind = "hard"
	BounceKindSoft BounceKind = "soft"
)

// BounceClassification is the provider's category of a bounce / block
// (SendGrid's seven bounce classifications, snake_cased; other providers map
// onto the same set).
type BounceClassification string

const (
	BounceClassificationInvalidAddress     BounceClassification = "invalid_address"
	BounceClassificationTechnicalFailure   BounceClassification = "technical_failure"
	BounceClassificationContent            BounceClassification = "content"
	BounceClassificationReputation         BounceClassification = "reputation"
	BounceClassificationVolume             BounceClassification = "volume"
	BounceClassificationMailboxUnavailable BounceClassification = "mailbox_unavailable"
	BounceClassificationUnclassified       BounceClassification = "unclassified"
)

// MessageDeliveryStatus is the PROVIDER-side outcome of an outbound message
// (Message.Delivery.Status), a separate axis from MessageStatus: a message
// stays status=sent at the platform level once the provider accepted it,
// while delivery moves sent → delivered | deferred | bounced | dropped as the
// provider reports. Nil delivery = the channel reports nothing.
type MessageDeliveryStatus string

const (
	MessageDeliveryStatusSent      MessageDeliveryStatus = "sent"
	MessageDeliveryStatusDelivered MessageDeliveryStatus = "delivered"
	MessageDeliveryStatusDeferred  MessageDeliveryStatus = "deferred"
	MessageDeliveryStatusBounced   MessageDeliveryStatus = "bounced"
	MessageDeliveryStatusDropped   MessageDeliveryStatus = "dropped"
)

// ConversationTagQuestionType discriminates a tag definition's question and
// is 1:1 with agentmodel.DecisionQuestionType: boolean ("is this present?"),
// choice ("which one?"), score ("where on this ordered scale?").
type ConversationTagQuestionType string

const (
	ConversationTagQuestionTypeBoolean ConversationTagQuestionType = "boolean"
	ConversationTagQuestionTypeChoice  ConversationTagQuestionType = "choice"
	ConversationTagQuestionTypeScore   ConversationTagQuestionType = "score"
)

// IsKnownConversationTagQuestionType reports whether the token is one of the
// three question types.
func IsKnownConversationTagQuestionType(questionType ConversationTagQuestionType) bool {
	switch questionType {
	case ConversationTagQuestionTypeBoolean, ConversationTagQuestionTypeChoice, ConversationTagQuestionTypeScore:
		return true
	}
	return false
}

// ConversationTagScope is what a tag anchors to: the whole conversation (one
// value per conversation), one message (a verdict per message), or a span
// (character ranges inside a message, or message-to-message ranges).
type ConversationTagScope string

const (
	ConversationTagScopeConversation ConversationTagScope = "conversation"
	ConversationTagScopeMessage      ConversationTagScope = "message"
	ConversationTagScopeSpan         ConversationTagScope = "span"
)

func IsKnownConversationTagScope(scope ConversationTagScope) bool {
	switch scope {
	case ConversationTagScopeConversation, ConversationTagScopeMessage, ConversationTagScopeSpan:
		return true
	}
	return false
}

// ConversationOutcomeSource says who set a conversation's outcome.
type ConversationOutcomeSource string

const (
	ConversationOutcomeSourceUser  ConversationOutcomeSource = "user"
	ConversationOutcomeSourceModel ConversationOutcomeSource = "model"
	// system: the service told from the channel's own facts (a call nobody
	// answered, a meeting nobody joined) — like model, never over a user's.
	ConversationOutcomeSourceSystem ConversationOutcomeSource = "system"
)

// ConversationObjectiveMeasureKind is how an objective definition's
// achievement is told: tag (a tag on a tag definition meets a value
// condition) or outcome (the conversation's outcome is one of a set).
type ConversationObjectiveMeasureKind string

const (
	ConversationObjectiveMeasureTag     ConversationObjectiveMeasureKind = "tag"
	ConversationObjectiveMeasureOutcome ConversationObjectiveMeasureKind = "outcome"
)

func IsKnownConversationObjectiveMeasureKind(kind ConversationObjectiveMeasureKind) bool {
	return kind == ConversationObjectiveMeasureTag || kind == ConversationObjectiveMeasureOutcome
}

// ConversationObjectiveStatus is an objective's standing on a conversation:
// open (not yet, or no longer, achieved) or achieved. Whether an achieved
// standing is still provisional is a separate flag (IsProvisional), never a
// third status — the objective IS achieved; the evidence is what may still
// change.
type ConversationObjectiveStatus string

const (
	ConversationObjectiveStatusOpen     ConversationObjectiveStatus = "open"
	ConversationObjectiveStatusAchieved ConversationObjectiveStatus = "achieved"
)

func IsKnownConversationObjectiveStatus(status ConversationObjectiveStatus) bool {
	return status == ConversationObjectiveStatusOpen || status == ConversationObjectiveStatusAchieved
}

// ConversationObjectiveSource says who achieved an objective: a person (a
// user tag or a hand-picked outcome), the model (a detected tag or outcome)
// or the system (a channel-level outcome the service set by itself). Same
// vocabulary as ConversationOutcomeSource and the tag source.
type ConversationObjectiveSource string

const (
	ConversationObjectiveSourceUser   ConversationObjectiveSource = "user"
	ConversationObjectiveSourceModel  ConversationObjectiveSource = "model"
	ConversationObjectiveSourceSystem ConversationObjectiveSource = "system"
)

func IsKnownConversationObjectiveSource(source ConversationObjectiveSource) bool {
	switch source {
	case ConversationObjectiveSourceUser, ConversationObjectiveSourceModel, ConversationObjectiveSourceSystem:
		return true
	}
	return false
}

// ConversationPhaseStatus is where a conversation stands in one of its
// type's phases — see ConversationPhaseProgress.
type ConversationPhaseStatus string

const (
	ConversationPhaseStatusDone      ConversationPhaseStatus = "done"
	ConversationPhaseStatusCurrent   ConversationPhaseStatus = "current"
	ConversationPhaseStatusUpcoming  ConversationPhaseStatus = "upcoming"
	ConversationPhaseStatusUntracked ConversationPhaseStatus = "untracked"
)

// ConversationTagBasis is WHAT a definition is judged over: the conversation
// (its messages — the default, windowed per trigger) or the summary (the
// final summary plus the humans' notes; conversation scope only, judged once
// the summary exists — never on a realtime trigger).
type ConversationTagBasis string

const (
	ConversationTagBasisConversation ConversationTagBasis = "conversation"
	ConversationTagBasisSummary      ConversationTagBasis = "summary"
)

func IsKnownConversationTagBasis(basis ConversationTagBasis) bool {
	switch basis {
	case ConversationTagBasisConversation, ConversationTagBasisSummary:
		return true
	}
	return false
}

// OrDefault reads an unset basis as conversation — rows and manifests written
// before the field existed mean exactly that.
func (basis ConversationTagBasis) OrDefault() ConversationTagBasis {
	if basis == "" {
		return ConversationTagBasisConversation
	}
	return basis
}

// ConversationTagRole is the special part a definition plays beyond being an
// observation. "" = none. outcome = THE result of the conversation: a choice
// question at conversation scope, one value per conversation, the human's
// choice beats the model's (the model never competes with a user-set
// outcome), surfaced in the softphone and the conversation header. phase is
// reserved for a later phase DETECTOR (today phase progress is derived from
// the objectives pinned to each phase, see ConversationPhaseProgress).
type ConversationTagRole string

const (
	ConversationTagRoleNone    ConversationTagRole = ""
	ConversationTagRoleOutcome ConversationTagRole = "outcome"
)

func IsKnownConversationTagRole(role ConversationTagRole) bool {
	switch role {
	case ConversationTagRoleNone, ConversationTagRoleOutcome:
		return true
	}
	return false
}

// ConversationTagEvaluatorKind selects the model path a definition is judged
// by: decide (agent-service's calibrated typed decision — probabilities, no
// prose, no localisation) or reason (a schema-constrained generation that
// returns rationale + verbatim anchors; required for span scope).
type ConversationTagEvaluatorKind string

const (
	ConversationTagEvaluatorDecide ConversationTagEvaluatorKind = "decide"
	ConversationTagEvaluatorReason ConversationTagEvaluatorKind = "reason"
)

func IsKnownConversationTagEvaluatorKind(kind ConversationTagEvaluatorKind) bool {
	return kind == ConversationTagEvaluatorDecide || kind == ConversationTagEvaluatorReason
}

// ConversationTagTrigger is WHY an evaluation ran: realtime (the debounced
// window after new messages), completion (the conversation completed — final
// transcript + summary for spoken media, End for the rest) or manual (POST
// /conversations/:id/tags/evaluate). A tag set's evaluate_on lists the
// automatic ones it subscribes to; manual ignores it.
type ConversationTagTrigger string

const (
	ConversationTagTriggerRealtime   ConversationTagTrigger = "realtime"
	ConversationTagTriggerCompletion ConversationTagTrigger = "completion"
	ConversationTagTriggerManual     ConversationTagTrigger = "manual"
)

func IsKnownConversationTagTrigger(trigger ConversationTagTrigger) bool {
	switch trigger {
	case ConversationTagTriggerRealtime, ConversationTagTriggerCompletion, ConversationTagTriggerManual:
		return true
	}
	return false
}

// ConversationTagSource is who produced a tag: the evaluator (model) or a
// person (user).
type ConversationTagSource string

const (
	ConversationTagSourceModel ConversationTagSource = "model"
	ConversationTagSourceUser  ConversationTagSource = "user"
)

// ConversationTagStatus: pending = a provisional realtime observation on a
// spoken-medium conversation that is still live (a completion evaluation will
// replace it); active = current; dismissed = a person rejected it — kept as
// feedback and never re-created by a later evaluation.
type ConversationTagStatus string

const (
	ConversationTagStatusPending   ConversationTagStatus = "pending"
	ConversationTagStatusActive    ConversationTagStatus = "active"
	ConversationTagStatusDismissed ConversationTagStatus = "dismissed"
)

func IsKnownConversationTagStatus(status ConversationTagStatus) bool {
	switch status {
	case ConversationTagStatusPending, ConversationTagStatusActive, ConversationTagStatusDismissed:
		return true
	}
	return false
}

// ConversationTagEvaluationStatus is one evaluation's lifecycle: pending (a
// manual evaluation was accepted and not yet started), running, done, failed.
type ConversationTagEvaluationStatus string

const (
	ConversationTagEvaluationStatusPending ConversationTagEvaluationStatus = "pending"
	ConversationTagEvaluationStatusRunning ConversationTagEvaluationStatus = "running"
	ConversationTagEvaluationStatusDone    ConversationTagEvaluationStatus = "done"
	ConversationTagEvaluationStatusFailed  ConversationTagEvaluationStatus = "failed"
)

// MeetingBotStatus is the lifecycle of a MeetingBot: scheduled (a calendar bot
// the provider will send; an adhoc bot dispatched but not yet in the call) →
// joining → recording → ended | failed, or removed (a person withdrew Ava —
// terminal, and it suppresses re-scheduling for the meeting instance).
type MeetingBotStatus string

const (
	MeetingBotStatusScheduled MeetingBotStatus = "scheduled"
	MeetingBotStatusJoining   MeetingBotStatus = "joining"
	MeetingBotStatusRecording MeetingBotStatus = "recording"
	MeetingBotStatusEnded     MeetingBotStatus = "ended"
	MeetingBotStatusFailed    MeetingBotStatus = "failed"
	MeetingBotStatusRemoved   MeetingBotStatus = "removed"
)

// EmailSignatureAppliesTo says which emails a default signature is picked for:
// every email, only one that starts a conversation, or only a reply. A
// signature chosen by hand goes on any email.
type EmailSignatureAppliesTo string

const (
	EmailSignatureAppliesToAll   EmailSignatureAppliesTo = "all"
	EmailSignatureAppliesToNew   EmailSignatureAppliesTo = "new"
	EmailSignatureAppliesToReply EmailSignatureAppliesTo = "reply"
)

// MessageTemplateKind says what a message template holds: a whole message
// (subject and body) to start a step, a reply or a new email from, or a
// snippet, a piece of a body inserted where the cursor is.
type MessageTemplateKind string

const (
	MessageTemplateKindMessage MessageTemplateKind = "message"
	MessageTemplateKindSnippet MessageTemplateKind = "snippet"
	// MessageTemplateKindLayout is the frame of a designed email: html (and
	// optionally text) with `{{ content }}` where the body goes. A send names
	// it with `layout`; it is never sent on its own.
	MessageTemplateKindLayout MessageTemplateKind = "layout"
)
