package metaapi

import (
	"go.proteos.ai/model/common"
	datamodel "go.proteos.ai/model/data"
	"go.proteos.ai/model/meta"
)

type CreateListRequest struct {
	Slug            string                    `json:"slug" validate:"required"`
	ModuleSlug      string                    `json:"module_slug"`
	EntitySlug      string                    `json:"entity_slug" validate:"required"`
	Name            string                    `json:"name" validate:"required"`
	Columns         []metamodel.Column        `json:"columns" validate:"required"`
	Actions         []metamodel.PageAction    `json:"actions,omitempty"`
	SelectionMode   metamodel.SelectionMode   `json:"selection_mode,omitempty"`
	SuggestionsMode metamodel.SuggestionsMode `json:"suggestions_mode,omitempty"`
	// SuggestionsSourceTypes: see metamodel.List. Empty shows every draft.
	SuggestionsSourceTypes []datamodel.RecordDraftSourceType `json:"suggestions_source_types,omitempty"`
	// Layout and Board: see metamodel.List. An upsert of an existing list
	// that leaves one out keeps the stored value.
	Layout  metamodel.ListLayout   `json:"layout,omitempty"`
	Board   *metamodel.ListBoard   `json:"board,omitempty"`
	Sorting []metamodel.SortConfig `json:"sorting"`
	Filters []common.FilterGroup   `json:"filters"`
}

type UpdateListRequest struct {
	Name            *string                    `json:"name,omitempty"`
	ModuleSlug      *string                    `json:"module_slug,omitempty"`
	Columns         *[]metamodel.Column        `json:"columns,omitempty"`
	Actions         *[]metamodel.PageAction    `json:"actions,omitempty"`
	SelectionMode   *metamodel.SelectionMode   `json:"selection_mode,omitempty"`
	SuggestionsMode *metamodel.SuggestionsMode `json:"suggestions_mode,omitempty"`
	// SuggestionsSourceTypes: absent leaves them alone, [] clears them.
	SuggestionsSourceTypes *[]datamodel.RecordDraftSourceType `json:"suggestions_source_types,omitempty"`
	Layout                 *metamodel.ListLayout              `json:"layout,omitempty"`
	// Board: absent leaves it alone. It is kept while the layout is table.
	Board   *metamodel.ListBoard    `json:"board,omitempty"`
	Sorting *[]metamodel.SortConfig `json:"sorting,omitempty"`
	Filters *[]common.FilterGroup   `json:"filters,omitempty"`
}

type GetManyListsQuery struct {
	Slug         *string `json:"slug" db:"slug"`
	Name         *string `json:"name" db:"name"`
	ModuleSlug   *string `json:"module_slug" db:"module_slug"`
	NameContains *string `json:"name[contains]" db:"name" op:"contains"`
	EntitySlug   *string `json:"entity_slug" db:"entity_slug"`
	CreatedBy    *string `json:"created_by" db:"created_by->>'id'"`
	UpdatedBy    *string `json:"updated_by" db:"updated_by->>'id'"`
	common.Pagination
	common.Sorting
}

type GetManyListsResponse struct {
	Meta common.ResponseMeta `json:"meta"`
	Data []metamodel.List    `json:"data"`
}
