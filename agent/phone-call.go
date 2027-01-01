package agentmodel

// PhoneCallBriefing is what an agent is told about one call before it takes it.
type PhoneCallBriefing struct {
	// CanHandOff says that people can be rung when the caller asks for one.
	CanHandOff bool `json:"can_hand_off,omitempty"`
	// ResumesSessionId is the session of the agent's earlier part of this call.
	// The agent had handed the caller to a person, and nobody answered.
	ResumesSessionId string `json:"resumes_session_id,omitempty"`
	// Goal is why the agent calls. Set on a call the agent places, "" on one it
	// answers.
	Goal string `json:"goal,omitempty"`
	// Context is what the agent should know for the goal.
	Context string `json:"context,omitempty"`
	// VoicemailAction is what the caller of the call, such as a dialer queue,
	// wants the agent to do on an answering machine: leave_message or
	// hang_up. "" = the agent's own phone_config.voicemail_action.
	VoicemailAction string `json:"voicemail_action,omitempty"`
	// Contact is who the other side's number belongs to; nil when nobody known.
	Contact *PhoneCallContact `json:"contact,omitempty"`
	// RemembersContact says that the call is added to the contact's memory, also
	// when the number becomes a contact only with this call. agent-service fills
	// it in from the agent.
	RemembersContact bool `json:"remembers_contact,omitempty"`
}

// PhoneCallContact is the contact a phone number belongs to. The number alone
// decides: nobody has to give their name.
type PhoneCallContact struct {
	// Ids are the contact's id and the ids of the contacts merged into it, whose
	// memory stays in spaces of their own.
	Ids  []string `json:"ids"`
	Name string   `json:"name"`
	// Memory is what earlier conversations left; "" when none did. agent-service
	// fills it in from the contact's knowledge spaces.
	Memory string `json:"memory,omitempty"`
}
