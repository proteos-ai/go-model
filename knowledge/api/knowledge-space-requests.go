package knowledgeapi

import (
	"go.proteos.ai/model/common"
	knowledgemodel "go.proteos.ai/model/knowledge"
)

type CreateKnowledgeSpaceRequest struct {
	Slug        string  `json:"slug" validate:"required"`
	Name        string  `json:"name" validate:"required"`
	Description *string `json:"description,omitempty"`
	Color       *string `json:"color,omitempty"`
	Icon        *string `json:"icon,omitempty"`
}

// EnsureContactKnowledgeSpaceRequest names the contact whose space is wanted.
// Name is used when the space is created.
type EnsureContactKnowledgeSpaceRequest struct {
	ContactId string `json:"contact_id" validate:"required"`
	Name      string `json:"name" validate:"required"`
}

// UpdateKnowledgeSpaceRequest is a partial update. `slug` is deliberately absent:
// it is half the primary key, node rows reference it, and access grants name it —
// renaming would orphan both, so a rename is creating a different space.
type UpdateKnowledgeSpaceRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Color       *string `json:"color,omitempty"`
	Icon        *string `json:"icon,omitempty"`
}

// GetManyKnowledgeSpacesQuery filters the spaces of the org. The spaces of
// contacts are listed only when Scope or Slug asks for them: there is one per
// remembered contact, thousands in some orgs.
type GetManyKnowledgeSpacesQuery struct {
	Scope        *string `json:"scope" db:"scope"`
	Slug         *string `json:"slug" db:"slug"`
	Name         *string `json:"name" db:"name"`
	NameContains *string `json:"name[contains]" db:"name" op:"contains"`
	common.Pagination
	common.Sorting
}

type GetManyKnowledgeSpacesResponse struct {
	Meta common.ResponseMeta             `json:"meta"`
	Data []knowledgemodel.KnowledgeSpace `json:"data"`
}
