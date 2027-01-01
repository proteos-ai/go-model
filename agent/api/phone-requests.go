package agentapi

import agentmodel "go.proteos.ai/model/agent"

// PreparePhoneLineRequest asks that calls to an agent on the phone runtime can
// be dialled from now on.
type PreparePhoneLineRequest struct {
	AgentKey string `json:"agent_key" binding:"required"`
	// IsActingUserLent says that the caller has the agent work with its
	// acting user's permissions on their behalf, as a dialer queue the agent
	// works by itself does. It takes what naming that acting user takes: be
	// that user, or hold write permission on all agents.
	IsActingUserLent bool `json:"is_acting_user_lent,omitempty"`
}

// PreparePhoneLineResponse names the agent's acting user.
type PreparePhoneLineResponse struct {
	ActingUserId string `json:"acting_user_id"`
}

// CreateCallAgentSessionRequest asks for an address to dial a call to an agent on the
// phone runtime at.
type CreateCallAgentSessionRequest struct {
	AgentKey string `json:"agent_key" binding:"required"`
	// ConversationId is the call's conversation.
	ConversationId string `json:"conversation_id" binding:"required"`
	// Title is the title of the call's session.
	Title string `json:"title"`
	// Locale is the locale of the call; "" for the agent's own.
	Locale string `json:"locale,omitempty"`
	// Briefing is what the agent is told about the call.
	Briefing agentmodel.PhoneCallBriefing `json:"briefing"`
}

// CreateCallAgentSessionResponse is where to dial the call, once and within two
// minutes: SipUri carries a token that works for this call only.
type CreateCallAgentSessionResponse struct {
	SessionId string `json:"session_id"`
	// AgentName is who takes the call, for the call's record.
	AgentName   string `json:"agent_name"`
	SipUri      string `json:"sip_uri"`
	SipUsername string `json:"sip_username"`
	SipPassword string `json:"sip_password"`
}

// CallAgentSessionEnding is how the agent's part of a call ended.
type CallAgentSessionEnding string

const (
	// CallAgentSessionEndingFinished: the agent took the call and it is over.
	CallAgentSessionEndingFinished CallAgentSessionEnding = "finished"
	// CallAgentSessionEndingHandoff: the caller is to be put through to a person.
	CallAgentSessionEndingHandoff CallAgentSessionEnding = "handoff"
	// CallAgentSessionEndingFailed: the agent broke off in the middle of the call.
	CallAgentSessionEndingFailed CallAgentSessionEnding = "failed"
	// CallAgentSessionEndingNotTaken: the agent never spoke. The phone provider picks up
	// first and may then fail, which looks like an answered call.
	CallAgentSessionEndingNotTaken CallAgentSessionEnding = "not_taken"
)

// SettleCallAgentSessionResponse says what became of a call whose connection to the
// agent ended while the caller is still on the line.
type SettleCallAgentSessionResponse struct {
	Ending CallAgentSessionEnding `json:"ending"`
	// HandoffSummary is what the agent tells the person who takes over.
	HandoffSummary string `json:"handoff_summary,omitempty"`
}

// CallAgentSessionRecordResponse is what agent-service knows of a call.
type CallAgentSessionRecordResponse struct {
	// IsOver says that the call has ended and is fully reported.
	IsOver bool `json:"is_over"`
	// RemembersContact says that the agent keeps a memory of whom it speaks with.
	RemembersContact bool `json:"remembers_contact"`
	// Speech is what the agent and the other side said, in order, including the
	// part before a handoff that nobody answered.
	Speech []PhoneSpeech `json:"speech"`
}

// PhoneSpeech is one utterance on a call.
type PhoneSpeech struct {
	IsAgent bool   `json:"is_agent"`
	Text    string `json:"text"`
}

// ListPhoneVoicesQuery says which voices to list.
type ListPhoneVoicesQuery struct {
	// VoiceModelId is the agent's voice model (agentmodel.ModelConfig.VoiceModelId):
	// a voice model speaks its own voices only. "" lists the voices of an agent
	// with none.
	VoiceModelId string `form:"voice_model_id"`
}

// ListPhoneVoicesResponse is what a phone agent can speak with, the recommended
// voices first.
type ListPhoneVoicesResponse struct {
	Data []agentmodel.PhoneVoiceInfo `json:"data"`
	// HasLibrary is false when Data holds the recommended voices only: the org has
	// not connected the phone provider, or the caller may not read its connection.
	HasLibrary bool `json:"has_library"`
	// DefaultVoice is the voice of an agent that names none. On a voice model it
	// is also the voice of an agent that names one Data does not hold.
	DefaultVoice agentmodel.PhoneVoice `json:"default_voice"`
}
