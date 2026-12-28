package agentapi

import agentmodel "go.proteos.ai/model/agent"

// StartVoiceRequest enters voice on a session: the page opens a WebRTC
// connection to the voice provider, and this server creates the provider's
// session from the page's offer so the page never holds the provider's key.
type StartVoiceRequest struct {
	// SdpOffer is the WebRTC offer of the page's peer connection.
	SdpOffer string `json:"sdp_offer"`
}

// StartVoiceResponse is the voice session that started, the provider's answer to
// the page's offer, and the limits the page enforces by closing the session.
type StartVoiceResponse struct {
	VoiceSession agentmodel.VoiceSession `json:"voice_session"`
	SdpAnswer    string                  `json:"sdp_answer"`
	// IdleTimeoutSeconds is how long nobody may speak, while the voice model
	// listens, before the page leaves voice.
	IdleTimeoutSeconds int `json:"idle_timeout_seconds"`
	// MaxDurationSeconds is how long a voice session may last at most.
	MaxDurationSeconds int `json:"max_duration_seconds"`
	// StandbyAfterSeconds is how long nobody speaks before the voice provider
	// pauses the voice model (standby); speech wakes it. Zero: it never pauses.
	StandbyAfterSeconds int `json:"standby_after_seconds"`
	// MaxStandbySeconds is how long the voice model may stay paused in one
	// stretch before the page leaves voice.
	MaxStandbySeconds int `json:"max_standby_seconds"`
	// VoiceStyle is when the voice of the session's agent speaks: the page
	// tells a moderator's voice model when the conversation has gone quiet.
	VoiceStyle agentmodel.VoiceStyle `json:"voice_style"`
	// Opening is what the page tells the voice model when the connection opens,
	// so that it speaks first: the opening of the session's agent, on a session
	// nobody has written or spoken in yet. Empty: the voice model waits for the
	// person, unless the page has an opening of its own.
	Opening string `json:"opening,omitempty"`
}

// ListVoicesResponse is the voices an agent can speak with in a voice session.
type ListVoicesResponse struct {
	Data []agentmodel.VoiceInfo `json:"data"`
	// DefaultVoice is the id of the voice of an agent that names none, when the
	// org's default agent names none either.
	DefaultVoice string `json:"default_voice"`
	// OrgVoice is the id of the voice an agent of this org speaks with when it
	// names none: the voice of the org's default agent, else DefaultVoice.
	OrgVoice string `json:"org_voice"`
}

// SpeechSpeaker is who said an utterance of a voice session.
type SpeechSpeaker string

const (
	// SpeechSpeakerUser is the person: stored as a user.speech event.
	SpeechSpeakerUser SpeechSpeaker = "user"
	// SpeechSpeakerAgent is the voice assistant: stored as an agent.speech event.
	SpeechSpeakerAgent SpeechSpeaker = "agent"
)

// SpeechSegment is one finished utterance as the page heard it from the voice
// provider: the fields of agentmodel.SpeechPayload, and who spoke.
type SpeechSegment struct {
	Speaker SpeechSpeaker `json:"speaker"`
	Text    string        `json:"text"`
	StartMs int64         `json:"start_ms"`
	EndMs   int64         `json:"end_ms"`
}

// AppendSpeechRequest reports what was said in the session's active voice
// session since the last report, in the order said. A report may repeat what an
// earlier one held (the page sends again what it has no answer for): an
// utterance already in the log is not written twice.
type AppendSpeechRequest struct {
	// VoiceSessionId is the voice session the page reports for: the one it
	// started. A report for one that was replaced since is refused.
	VoiceSessionId string          `json:"voice_session_id"`
	Segments       []SpeechSegment `json:"segments"`
	// StartsTurn says the voice assistant handed a request over: after the
	// segments, a user.voice_request starts a turn of the session as the caller,
	// or is queued behind the turn that runs.
	StartsTurn bool `json:"starts_turn"`
	// DelegationId is the voice provider's delegation the request is of, with
	// StartsTurn only. A report that is sent again (its answer was lost) names
	// the same delegation, and the request is recorded once.
	DelegationId string `json:"delegation_id,omitempty"`
	// ClientTools is the page's client-tool catalog, honoured with StartsTurn
	// only (see AppendEventRequest.ClientTools).
	ClientTools []agentmodel.ClientToolSpec `json:"client_tools,omitempty"`
	// Context is model-only text for the request, with StartsTurn only: what a
	// typed message carries as its context (the application context of a
	// session whose first turn is a spoken one).
	Context string `json:"context,omitempty"`
}

// AppendSpeechResponse is the events the report wrote to the session's log.
type AppendSpeechResponse struct {
	Data []agentmodel.SessionEvent `json:"data"`
}

// EndVoiceRequest leaves voice: why, and how long the voice provider says the
// session lasted (the provider reports it to the page when the session closes).
type EndVoiceRequest struct {
	// VoiceSessionId is the voice session the page leaves: the one it started.
	VoiceSessionId  string                    `json:"voice_session_id"`
	EndReason       agentmodel.VoiceEndReason `json:"end_reason"`
	DurationSeconds *int64                    `json:"duration_seconds"`
	// StandbySeconds is how much of DurationSeconds the voice model was paused,
	// as the voice provider says; nil when the page did not learn it.
	StandbySeconds *int64 `json:"standby_seconds,omitempty"`
	// Segments is what was said since the page's last speech report. A page that
	// is being closed has one request left to send: this one carries both.
	Segments []SpeechSegment `json:"segments,omitempty"`
}

// TransferVoiceRequest moves the session's active voice session to another
// session, when the person is handed over to it or handed back: the connection
// to the voice provider stays as it is, and what the person asks for next runs
// as turns of the target session.
type TransferVoiceRequest struct {
	// VoiceSessionId is the voice session the page moves: the one it started.
	VoiceSessionId string `json:"voice_session_id"`
	// TargetSessionId is the session the person is handed to: one the session
	// delegated to, or the one that delegated to it.
	TargetSessionId string `json:"target_session_id"`
}

// TransferVoiceResponse is the voice session on its new session, and the
// session.voice_started written to that session's log: what the log holds up to
// it was not said to the voice model.
type TransferVoiceResponse struct {
	VoiceSession agentmodel.VoiceSession `json:"voice_session"`
	Started      agentmodel.SessionEvent `json:"started"`
	// VoiceStyle is the voice style of the agent the voice speaks for now.
	VoiceStyle agentmodel.VoiceStyle `json:"voice_style"`
	// IsTurnRunning is whether a turn of that session runs, as its log says up
	// to Started. The page follows the log from Started on, so it cannot read
	// there how a turn that began before it stands.
	IsTurnRunning bool `json:"is_turn_running"`
}

// InterruptVoiceRequest stops what the voice says now, in the caller's active
// voice session: the person moved on (they pressed an agent flow path), so the
// rest of the sentence is no longer wanted. Note is silent context the voice
// model reads once it has stopped, such as which path the person chose; empty
// for none.
type InterruptVoiceRequest struct {
	VoiceSessionId string `json:"voice_session_id"`
	Note           string `json:"note,omitempty"`
}
