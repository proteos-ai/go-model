package agentapi

import (
	"encoding/json"

	agentmodel "go.proteos.ai/model/agent"
	"go.proteos.ai/model/common"
)

// CreateSessionRequest opens a session against a configured agent. The agent must
// already be synced to the provider; Title is optional. ClientTools is the launching
// surface's client-tool catalog (custom tools the browser renders/executes) — attached
// to this session only, so a surface that can't service them simply omits them.
type CreateSessionRequest struct {
	AgentKey    string                      `json:"agent_key" validate:"required"`
	Title       *string                     `json:"title,omitempty"`
	ClientTools []agentmodel.ClientToolSpec `json:"client_tools,omitempty"`
	// VoiceInstructions replace the voice assistant's instructions in the voice
	// sessions of this session, at most 40,000 characters. {{delegate}} and
	// {{do_not_delegate}} in them stand for the words the voice model in use is
	// told to hand a request over with, and not to. No response or event returns
	// them.
	VoiceInstructions string `json:"voice_instructions,omitempty"`
	// IsVoiceRecorded has the voice provider record the voice sessions of this
	// session (see the voice recording route).
	IsVoiceRecorded bool `json:"is_voice_recorded,omitempty"`
	// AppSlug is the app the person has open, "" outside one. The session's agent
	// may delegate to the agents that app's configuration lists (see
	// agentmodel.Session.AppSlug).
	AppSlug string `json:"app_slug,omitempty"`
	// Locale is the language and region the session is held in, as a BCP-47 tag
	// ("de", "de-AT"). Omitted, the session takes the agent's.
	Locale string `json:"locale,omitempty"`
}

// AppendEventRequest posts a client event onto a session. Payload is raw JSON: it
// can only be decoded once Type is known, so the service decodes it via
// agentmodel.DecodeEventPayload (validating the shape per type) rather than the
// JSON binder. v1 accepts only client-postable user.* types (see
// logic.ValidateClientPostable).
type AppendEventRequest struct {
	Type agentmodel.EventType `json:"type" validate:"required"`
	// TurnId optionally lets the client supply the turn's id (a UUID) so it can
	// render the message optimistically under a stable identity that matches the
	// event echoed back over the stream. Omitted, the service mints one.
	TurnId  *string         `json:"turn_id,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
	// ClientTools is the sending surface's client-tool catalog (as on
	// CreateSessionRequest), honoured on user.message only. A surface that did not
	// create the session (it opened one by id) attaches its tools this way: when the
	// names differ from the session's current client tools they replace them before
	// the turn runs. Omitted, the session's tools are left as they are.
	ClientTools []agentmodel.ClientToolSpec `json:"client_tools,omitempty"`
	// AppSlug is the app the sending surface has open, honoured on user.message
	// only, like ClientTools: when it differs from the session's it replaces it
	// before the turn runs. Omitted, the session keeps its app; a surface outside
	// any app leaves it as it was.
	AppSlug string `json:"app_slug,omitempty"`
	// RejectIfRunning refuses a user.message posted while a turn runs with 409
	// session_running, instead of queueing it for the model (the default: the
	// running turn reads it with its next tool results where the runtime allows,
	// and it opens the session's next turn otherwise). For a caller that pairs
	// each message with the turn it starts and would rather retry later.
	RejectIfRunning bool `json:"reject_if_running,omitempty"`
}

// CreatedByMe is the created_by value that stands for the calling user.
const CreatedByMe = "me"

type GetManySessionsQuery struct {
	AgentKey *string `json:"agent_key" form:"agent_key" db:"agent_key"`
	// Status keeps sessions in the given status; several are comma-separated
	// ("running,idle,error").
	Status string `json:"status" form:"status" db:"status"`
	// Title keeps sessions whose title contains the text, ignoring case.
	Title *string `json:"title" form:"title" db:"title" op:"contains"`
	// CreatedBy keeps the sessions one user started: a user id, or "me" for the
	// caller. It narrows what the caller may see; it never widens it.
	CreatedBy *string `json:"created_by" form:"created_by"`
	// ParentSessionId keeps the sessions one session delegated to.
	ParentSessionId *string `json:"parent_session_id" form:"parent_session_id" db:"parent_session_id"`
	common.Pagination
	common.Sorting
}

type GetManySessionsResponse struct {
	Meta common.ResponseMeta  `json:"meta"`
	Data []agentmodel.Session `json:"data"`
}

// GetSessionEventsQuery is a forward cursor over the event log. AfterSeq is the
// exclusive lower bound (the client's last-seen seq); Order defaults to asc
// (chronological). It reads from Postgres (the durable channel); the live channel
// is the SSE endpoint.
type GetSessionEventsQuery struct {
	AfterSeq int64  `json:"after_seq" form:"after_seq"`
	Limit    int    `json:"limit" form:"limit"`
	Order    string `json:"order" form:"order"` // asc | desc; default asc
	// Types optionally restricts the result to specific event types. Accepts a
	// comma-separated list (e.g. "agent.message,agent.tool_use"), translated to a
	// `type IN (...)` filter by the shared url-to-db helper; omitted, every type
	// is returned.
	Types string `json:"types" form:"types" db:"type"`
}

type GetSessionEventsResponse struct {
	Meta common.ResponseMeta       `json:"meta"`
	Data []agentmodel.SessionEvent `json:"data"`
}
