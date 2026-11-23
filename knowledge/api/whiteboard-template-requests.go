package knowledgeapi

import (
	"encoding/json"

	"go.proteos.ai/model/common"
	knowledgemodel "go.proteos.ai/model/knowledge"
)

type CreateWhiteboardTemplateRequest struct {
	Name        string          `json:"name" validate:"required"`
	Description *string         `json:"description,omitempty"`
	Category    *string         `json:"category,omitempty"`
	Elements    json.RawMessage `json:"elements" validate:"required" bun:"type:jsonb"`
}

// UpdateWhiteboardTemplateRequest changes only the fields present. Elements
// replace the template's elements whole.
type UpdateWhiteboardTemplateRequest struct {
	Name        *string         `json:"name,omitempty"`
	Description *string         `json:"description,omitempty"`
	Category    *string         `json:"category,omitempty"`
	Elements    json.RawMessage `json:"elements,omitempty" bun:"type:jsonb"`
}

type GetManyWhiteboardTemplatesQuery struct {
	Category     *string `json:"category" db:"category"`
	NameContains *string `json:"name[contains]" db:"name" op:"contains"`
	common.Pagination
	common.Sorting
}

type GetManyWhiteboardTemplatesResponse struct {
	Meta common.ResponseMeta                         `json:"meta"`
	Data []knowledgemodel.WhiteboardTemplateMetadata `json:"data"`
}
