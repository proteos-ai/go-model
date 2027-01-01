package agentmodel

import (
	"slices"
	"strings"
)

// PhoneVoice names a voice an agent can speak with on the phone. It is the key
// of one of the recommended PhoneVoices, whose settings the platform has tuned,
// or a voice of the phone provider's library as "<voice provider>:<voice id>",
// such as "cartesia:cd7b67f4-22a4-49a0-a197-3fa16f7e64d4".
type PhoneVoice string

const (
	PhoneVoiceMatilda           PhoneVoice = "matilda"
	PhoneVoiceMarin             PhoneVoice = "marin"
	PhoneVoiceSarah             PhoneVoice = "sarah"
	PhoneVoiceSarahMultilingual PhoneVoice = "sarah-multilingual"
	PhoneVoiceSeraphina         PhoneVoice = "seraphina"
)

// DefaultPhoneVoice is the voice of a phone agent that names none.
const DefaultPhoneVoice = PhoneVoiceMatilda

// PhoneVoices are the recommended voices.
var PhoneVoices = []PhoneVoice{PhoneVoiceMatilda, PhoneVoiceMarin, PhoneVoiceSarah, PhoneVoiceSarahMultilingual, PhoneVoiceSeraphina}

const (
	PhoneVoiceProviderElevenLabs = "11labs"
	PhoneVoiceProviderOpenAi     = "openai"
	PhoneVoiceProviderCartesia   = "cartesia"
	PhoneVoiceProviderAzure      = "azure"
	PhoneVoiceProviderVapi       = "vapi"
)

// PhoneVoiceProviders are the voice providers whose library voices an agent can
// speak with.
var PhoneVoiceProviders = []string{PhoneVoiceProviderElevenLabs, PhoneVoiceProviderOpenAi, PhoneVoiceProviderCartesia,
	PhoneVoiceProviderAzure, PhoneVoiceProviderVapi}

// NewLibraryPhoneVoice names a voice of the library.
func NewLibraryPhoneVoice(provider string, voiceId string) PhoneVoice {
	return PhoneVoice(provider + ":" + voiceId)
}

// Library splits the name of a library voice. isLibrary is false for any other
// name, and for a provider that is none of PhoneVoiceProviders.
func (voice PhoneVoice) Library() (provider string, voiceId string, isLibrary bool) {
	// Azure's voice ids contain colons themselves.
	provider, voiceId, _ = strings.Cut(string(voice), ":")
	if voiceId == "" || !slices.Contains(PhoneVoiceProviders, provider) {
		return "", "", false
	}
	return provider, voiceId, true
}

// PhoneVoiceInfo describes a voice to the person who picks one.
type PhoneVoiceInfo struct {
	Id   PhoneVoice `json:"id"`
	Name string     `json:"name"`
	// Provider is one of PhoneVoiceProviders.
	Provider string `json:"provider"`
	// IsRecommended is set on PhoneVoices.
	IsRecommended bool `json:"is_recommended"`
	// Language is the BCP-47 tag of the language the voice is made for; "" for a
	// voice that speaks many.
	Language string `json:"language"`
	Gender   string `json:"gender"`
	Accent   string `json:"accent"`
	// PreviewUrl is a recording of the voice; "" when there is none.
	PreviewUrl string `json:"preview_url"`
}

// PhoneConfig is what an agent on the phone runtime has beyond any other agent.
// Agents of the other runtimes keep it empty.
type PhoneConfig struct {
	// Voice is the voice the agent speaks with; "" is DefaultPhoneVoice.
	Voice PhoneVoice `json:"voice"`
	// Greeting is the first thing the caller hears; "" is the platform's
	// greeting in the session's locale. Whatever it says, the caller must learn
	// from it that they speak to an AI.
	Greeting string `json:"greeting"`
	// Opening is the first thing a person hears on a call the agent places; ""
	// is the platform's opening in the session's locale, which says that an AI
	// calls and that the call is recorded. The agent's owner decides what an
	// opening of their own says.
	Opening string `json:"opening"`
	// ActingUserId is the user whose permissions the agent's tools run with. A
	// caller is a stranger whose number can be faked, so the agent needs one
	// before it can take a call.
	ActingUserId string `json:"acting_user_id"`
	// VoicemailAction is what the agent does when an answering machine picks
	// up a call it placed: leave_message (say who called, never why; also "")
	// or hang_up. A dialer queue may override it for its calls.
	VoicemailAction string `json:"voicemail_action"`
}
