package knowledgemodel

import (
	"encoding/json"
	"time"

	"go.proteos.ai/model/common"
)

// WhiteboardTemplateMetadata is a whiteboard template without its elements:
// what lists return, so browsing templates never moves their drawings.
type WhiteboardTemplateMetadata struct {
	Id          string  `json:"id" sortable:""`
	OrgId       string  `json:"org_id"`
	Name        string  `json:"name" sortable:""`
	Description *string `json:"description,omitempty"`
	// Category groups templates in the Library sidebar, e.g. "BPMN".
	Category     *string        `json:"category,omitempty" sortable:""`
	ElementCount int            `json:"element_count"`
	CreatedAt    time.Time      `json:"created_at" sortable:""`
	CreatedBy    common.UserRef `json:"created_by"`
	UpdatedAt    time.Time      `json:"updated_at" sortable:""`
	UpdatedBy    common.UserRef `json:"updated_by"`
}

// WhiteboardTemplate is a reusable piece of a whiteboard, shared with the whole
// org: its metadata plus its Excalidraw elements (a JSON array). No versions:
// an update overwrites it.
type WhiteboardTemplate struct {
	WhiteboardTemplateMetadata
	Elements json.RawMessage `json:"elements" bun:"type:jsonb"`
}
