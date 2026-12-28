package agentmodel

// VoiceConfig is how an agent sounds in a voice session: the voice it speaks
// with, its manner and what it says first. It is read when voice is entered or
// handed over to a session of the agent, so a change applies to the next voice
// session. An agent on the phone runtime speaks through the phone provider and
// has a PhoneConfig instead.
type VoiceConfig struct {
	// Voice is the id of a voice of the voice provider (VoiceInfo.Id), such as
	// "juni"; "" is the voice of the org's default agent, and the provider's
	// when that agent names none either. A voice session keeps the voice it
	// started with, also after a hand-over to another agent.
	Voice string `json:"voice"`
	// Instructions say how this agent speaks: tone, pace, what to leave out.
	// They are added to the instructions of the agent's voice; "" adds nothing.
	Instructions string `json:"instructions"`
	// Opening is what the voice says first when voice is entered on a session
	// nobody has written or spoken in yet; "" lets it wait for the person.
	Opening string `json:"opening"`
}

// VoiceInfo describes a voice of the voice provider to the person who picks
// one.
type VoiceInfo struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	// Language is the BCP-47 tag of the language the voice is made for; "" when
	// the provider names none. A voice speaks other languages too.
	Language string `json:"language"`
	// Accent is the regional influence on how the voice speaks, such as
	// "British"; "" when the provider names none.
	Accent string `json:"accent"`
	// Presentation is "feminine" or "masculine"; "" when the provider does not
	// say.
	Presentation string `json:"presentation"`
	// PreviewUrl is a recording of the voice, as a path of the web app; ""
	// when there is none.
	PreviewUrl string `json:"preview_url"`
}
