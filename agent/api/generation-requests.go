package agentapi

import (
	"encoding/json"

	agentmodel "go.proteos.ai/model/agent"
)

// GenerateRequest is the body of POST /agents/v1/models/generate — a single,
// stateless model call. It mirrors agentmodel.GenerationRequest; the controller
// maps it onto the domain value. Model is optional (empty model_id resolves to the
// service default); Content carries the message body as the shared ContentBlock
// vocabulary (text | file). The response is a bare agentmodel.GenerationResult.
type GenerateRequest struct {
	Model   agentmodel.ModelConfig    `json:"model"`
	System  string                    `json:"system,omitempty"`
	Content []agentmodel.ContentBlock `json:"content" validate:"required,min=1"`
	// OutputSchema, when non-empty, is the JSON Schema of the structured reply —
	// generation is forced through a schema-constrained tool and the result
	// carries the structured value as output.
	OutputSchema json.RawMessage `json:"output_schema,omitempty"`
	// Feature names the use the call serves (short snake_case, e.g.
	// conversation_summary), recorded on its ai.tokens usage. Optional:
	// empty is metered as unspecified.
	Feature string `json:"feature,omitempty"`
}

// ToGenerationRequest maps the wire DTO onto the domain value.
func (request GenerateRequest) ToGenerationRequest() agentmodel.GenerationRequest {
	return agentmodel.GenerationRequest{
		Model:        request.Model,
		System:       request.System,
		Content:      request.Content,
		OutputSchema: request.OutputSchema,
		Feature:      request.Feature,
	}
}

// ListModelsResponse wraps the model catalog in the `data` envelope the other
// list endpoints use.
type ListModelsResponse struct {
	Data []agentmodel.ModelInfo `json:"data"`
}
