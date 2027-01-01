package conversationapi

import (
	"time"

	conversationmodel "go.proteos.ai/model/conversation"
)

// MintCallTokenRequest is the body of POST /conversations/v1/calls/token —
// the softphone's browser-calling grant for ONE connection. The client
// identity is derived server-side from the authenticated user, never from the
// request.
type MintCallTokenRequest struct {
	ConnectionId string `json:"connection_id" validate:"required"`
}

// PlaceCallRequest is the body of POST /conversations/v1/calls: an agent on the
// phone runtime calls one person. The response is the call's conversation, which
// exists before the phone rings.
type PlaceCallRequest struct {
	ConnectionId string `json:"connection_id" validate:"required"`
	AgentKey     string `json:"agent_key" validate:"required"`
	// ToNumber is the number to call, in E.164.
	ToNumber string `json:"to_number" validate:"required,e164"`
	// FromNumber is the connected number the call comes from; "" for the
	// connection's first one.
	FromNumber string `json:"from_number,omitempty" validate:"omitempty,e164"`
	// Goal is why the agent calls and what it should achieve.
	Goal string `json:"goal" validate:"required,max=2000"`
	// Context is what the agent should know for that.
	Context string `json:"context,omitempty" validate:"max=8000"`
	// Locale is the locale of the call; "" for the agent's own.
	Locale string `json:"locale,omitempty" validate:"max=35"`
	// Purpose is what the person must not have opted out of (see
	// SendMessageRequest.Purpose).
	Purpose conversationmodel.Purpose `json:"purpose,omitempty" validate:"max=32"`
	// TypeKey is the conversation type of the call, whose outcomes it can end with.
	TypeKey string `json:"type_key,omitempty"`
	// VoicemailAction is what the agent does on an answering machine:
	// leave_message (say who called, never why; also "") or hang_up.
	VoicemailAction string `json:"voicemail_action,omitempty" validate:"omitempty,oneof=leave_message hang_up"`
	// DialerQueueItem is the queue item the call is placed for; nil for a
	// call no queue placed. It is stored on the conversation's metadata
	// under PlacedCallItemMetadataKey.
	DialerQueueItem *PlacedCallItem `json:"dialer_queue_item,omitempty"`
}

// PlacedCallItemMetadataKey holds, on a conversation a queue placed, the
// item it was placed for.
const PlacedCallItemMetadataKey = "dialer_queue_item"

// PlacedCallItem names a dialer queue item and the record it is about, so a
// conversation can be traced back to both.
type PlacedCallItem struct {
	Id            string `json:"id" validate:"required,max=64"`
	DialerQueueId string `json:"dialer_queue_id" validate:"max=64"`
	EntitySlug    string `json:"entity_slug,omitempty" validate:"max=128"`
	RecordId      string `json:"record_id,omitempty" validate:"max=128"`
	DedupeKey     string `json:"dedupe_key,omitempty" validate:"max=255"`
}

// CallEligibilityRequest is the body of POST
// /conversations/v1/calls/eligibility: may this number be phoned now from this
// connection? The answer is a SendEligibility. Nothing is placed or recorded.
type CallEligibilityRequest struct {
	ConnectionId string `json:"connection_id" validate:"required"`
	// ToNumber is the number that would be called, in E.164.
	ToNumber string `json:"to_number" validate:"required,e164"`
	// Purpose is what the person must not have opted out of (see
	// SendMessageRequest.Purpose).
	Purpose conversationmodel.Purpose `json:"purpose,omitempty" validate:"max=32"`
}

// PhoneNumberStatus says which system answers a provider phone number:
// connected to this platform (calls become conversations and ring in-app),
// in use by another integration provider-side (connecting takes it over,
// disconnecting restores it), or configured nowhere (available).
type PhoneNumberStatus string

const (
	PhoneNumberStatusConnected PhoneNumberStatus = "connected"
	PhoneNumberStatusAvailable PhoneNumberStatus = "available"
	PhoneNumberStatusInUse     PhoneNumberStatus = "in_use"
)

// RoutingTargetType discriminates a routing target: one platform user, a team
// (expanded to its direct members at ring time, so team edits apply to the very
// next call), or an agent on the phone runtime.
type RoutingTargetType string

const (
	RoutingTargetUser RoutingTargetType = "user"
	RoutingTargetTeam RoutingTargetType = "team"
	// RoutingTargetAgent takes the call before anybody rings: the users and
	// teams next to it ring only when the agent cannot be reached. A routing has
	// at most one.
	RoutingTargetAgent RoutingTargetType = "agent"
)

// RoutingTarget is one dispatch target. Id is a platform user id for
// type=user, a team slug for type=team (teams are slug-keyed config) and an
// agent key for type=agent.
type RoutingTarget struct {
	Type RoutingTargetType `json:"type"`
	Id   string            `json:"id"`
}

// PhoneNumberRouting is the user-level dispatch config of a connected number:
// who a call rings. v1 rings every user and team in parallel (first accept
// wins; only registered softphones actually ring), after the agent if there is
// one; the object shape leaves
// room for later strategy/ordering options without a wire break. Empty
// targets fall back to the connection-wide routing, then busy.
type PhoneNumberRouting struct {
	Targets []RoutingTarget `json:"targets"`
}

// PhoneNumber is one provider phone number on a phone connection. ExternalId
// is the provider-side number identity (house convention — vendor vocabulary
// like "sid" stays inside the adapter).
type PhoneNumber struct {
	ExternalId   string            `json:"external_id"`
	PhoneNumber  string            `json:"phone_number"`
	FriendlyName string            `json:"friendly_name"`
	Status       PhoneNumberStatus `json:"status"`
	// UsedBy is a DISPLAY-ONLY, provider-worded description of what an in_use
	// number is used by ("https://…", "another Twilio application"). Never
	// parsed, never round-tripped; empty unless status=in_use.
	UsedBy  string             `json:"used_by,omitempty"`
	Routing PhoneNumberRouting `json:"routing"`
}

// UpdatePhoneNumberRequest is the body of
// PUT /conversations/v1/connections/:id/phone-numbers/:externalId — the
// routing update. Connecting/disconnecting the number itself are actions
// (POST …/:externalId/connect, POST …/:externalId/disconnect).
type UpdatePhoneNumberRequest struct {
	// Routing replaces the number's dispatch config; empty targets clear the
	// mapping back to the connection-wide fallback.
	Routing *PhoneNumberRouting `json:"routing,omitempty"`
}

// SetCallRecordingRequest is the body of
// PUT /conversations/v1/conversations/:id/recording — the in-call recording
// control on a live phone conversation. true starts (or resumes) the
// recording, false pauses it. A recording that did not run from answer to
// hangup is marked partial on the conversation.
type SetCallRecordingRequest struct {
	IsRecordingEnabled bool `json:"is_recording_enabled"`
}

// CallTokenResponse is the minted browser-calling grant the softphone hands
// to the vendor's JS SDK (Twilio Voice: `new Device(token, { edge })`).
// Clients refresh by calling the endpoint again (the SDK's tokenWillExpire
// event is the cue).
type CallTokenResponse struct {
	Token    string `json:"token"`
	Identity string `json:"identity"`
	// Edge is the vendor edge the SDK should connect through ("dublin" for the
	// EU default); empty means the SDK default.
	Edge      string    `json:"edge,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
}

// PlaceLineRequest is the body of POST /conversations/v1/calls/lines: ring one
// number for a dialer session that dials in parallel. Nobody speaks on the
// line by itself: once it is answered the phone provider asks the dialer's
// webhooks, which name the call by CallId, what the person gets to hear. No
// conversation is made here; the dialer opens one when a person is put through.
type PlaceLineRequest struct {
	ConnectionId string `json:"connection_id" validate:"required"`
	// CallId is the dialer's id of the call. It rides on the provider's
	// callbacks to the dialer.
	CallId string `json:"call_id" validate:"required,uuid"`
	// ToNumber is the number to ring, in E.164.
	ToNumber string `json:"to_number" validate:"required,e164"`
	// FromNumber is the connected number the call comes from; "" for the
	// connection's first one.
	FromNumber string `json:"from_number,omitempty" validate:"omitempty,e164"`
	// RingSeconds is how long the line rings before it counts as not answered.
	RingSeconds int `json:"ring_seconds" validate:"min=15,max=120"`
	// Purpose is what the person must not have opted out of.
	Purpose conversationmodel.Purpose `json:"purpose,omitempty" validate:"max=32"`
	// MachineDetection is who tells a person from an answering machine on
	// the line. "" = the provider, as before the dialer could choose.
	MachineDetection conversationmodel.MachineDetection `json:"machine_detection,omitempty" validate:"omitempty,oneof=off provider model"`
}

// PlaceLineResponse names the line at the phone provider.
type PlaceLineResponse struct {
	ExternalCallId string `json:"external_call_id"`
	// FromNumber is the number the line was placed from.
	FromNumber string `json:"from_number"`
}

// EndLineRequest is the body of POST /conversations/v1/calls/lines/end: hang
// up a line, ringing or answered.
type EndLineRequest struct {
	ConnectionId   string `json:"connection_id" validate:"required"`
	ExternalCallId string `json:"external_call_id" validate:"required,max=128"`
}
