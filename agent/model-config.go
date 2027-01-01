package agentmodel

// ModelConfig is the inline LLM configuration an Agent runs with. A provider /
// credentials registry is deferred; v1 carries the model id plus optional
// sampling knobs.
type ModelConfig struct {
	ModelId string `json:"model_id"`
	// VoiceModelId is the model that hears and speaks for the agent, one of the
	// catalog's voice models (ModelInfo.IsVoiceModel), such as "gpt-live-1.1";
	// "" is the default. ModelId does the work the voice model hands over. A
	// phone agent without one takes its calls on ModelId with a transcriber and
	// a voice around it; any other agent then speaks through the voice model of
	// the org's default agent, else the platform's.
	VoiceModelId string   `json:"voice_model_id"`
	Temperature  *float64 `json:"temperature,omitempty"`
	MaxTokens    *int     `json:"max_tokens,omitempty"`
	Thinking     *bool    `json:"thinking,omitempty"`
}

// The model providers an agent's model can come from. A ModelInfo names one, and
// so does stored reasoning (ReasoningPayload.Provider).
const (
	ModelProviderAnthropic = "anthropic"
	ModelProviderOpenAi    = "openai"
	ModelProviderGoogle    = "google"
)

// ModelInfo describes one model an agent can be configured with.
type ModelInfo struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	// Provider is the model provider that serves the model (ModelProvider*).
	Provider string `json:"provider"`
	// Runtimes are the runtimes an agent with this model can run on. A voice
	// model has none: it is an agent's voice model, not its model.
	Runtimes []Runtime `json:"runtimes"`
	// IsVoiceModel is set on a model that hears and speaks itself, which an
	// agent takes as its ModelConfig.VoiceModelId.
	IsVoiceModel bool `json:"is_voice_model"`
	// ContextWindow is how many tokens one request to the model can hold, input
	// and output together. Zero when it is not known.
	ContextWindow int64 `json:"context_window,omitempty"`
	// SupportsImages is whether the model reads images and PDFs sent with the
	// conversation. A model that does not gets a note naming each file instead.
	SupportsImages bool `json:"supports_images"`
}
