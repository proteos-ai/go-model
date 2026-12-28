package metaapi

import (
	"go.proteos.ai/model/common"
	"go.proteos.ai/model/meta"
)

type CreateAppConfigurationRequest struct {
	Slug            string             `json:"slug" validate:"required"`
	ModuleSlug      string             `json:"module_slug"`
	AppSlug         string             `json:"app_slug" validate:"required"`
	ProfileSlug     string             `json:"profile_slug"`
	Home            *metamodel.AppHome `json:"home,omitempty"`
	MenuSlug        string             `json:"menu_slug,omitempty"`
	DefaultAgentKey string             `json:"default_agent_key,omitempty"`
	AgentKeys       []string           `json:"agent_keys,omitempty"`
	// AgentExtensionKeys: the agent extensions whose in_app parts apply in
	// this app. Not validated here (agent-service references).
	AgentExtensionKeys []string                                `json:"agent_extension_keys,omitempty"`
	RecordPages        map[string]metamodel.RecordPageBinding  `json:"record_pages,omitempty"`
	ActionPages        map[string]metamodel.TriggerPageBinding `json:"action_pages,omitempty"`
	WorkflowPages      map[string]metamodel.TriggerPageBinding `json:"workflow_pages,omitempty"`
	// SearchableEntities: entity slugs the command palette searches inside
	// this app. Each must name an existing entity.
	SearchableEntities []string `json:"searchable_entities,omitempty"`
}

// UpdateAppConfigurationRequest is a partial update. app_slug and profile_slug
// are the row's identity (unique together) and are not updatable — delete and
// recreate to rebind. Home / AgentKeys / RecordPages are tri-state via
// common.Optional so a caller can clear them (null) as well as set them.
type UpdateAppConfigurationRequest struct {
	ModuleSlug         *string                                  `json:"module_slug,omitempty"`
	Home               common.Optional[metamodel.AppHome]       `json:"home" bun:"-"`
	MenuSlug           *string                                  `json:"menu_slug,omitempty"`
	DefaultAgentKey    *string                                  `json:"default_agent_key,omitempty"`
	AgentKeys          *[]string                                `json:"agent_keys,omitempty"`
	AgentExtensionKeys *[]string                                `json:"agent_extension_keys,omitempty"`
	RecordPages        *map[string]metamodel.RecordPageBinding  `json:"record_pages,omitempty"`
	ActionPages        *map[string]metamodel.TriggerPageBinding `json:"action_pages,omitempty"`
	WorkflowPages      *map[string]metamodel.TriggerPageBinding `json:"workflow_pages,omitempty"`
	SearchableEntities *[]string                                `json:"searchable_entities,omitempty"`
}

type GetManyAppConfigurationsQuery struct {
	Slug        *string `json:"slug" db:"slug"`
	ModuleSlug  *string `json:"module_slug" db:"module_slug"`
	AppSlug     *string `json:"app_slug" db:"app_slug"`
	ProfileSlug *string `json:"profile_slug" db:"profile_slug"`
	// IsDefault selects the default rows (profile_slug = '') when true, the profile
	// overrides when false. A dedicated flag because an empty profile_slug
	// cannot travel as a query parameter (every SDK drops empty strings). No
	// db tag: the repository applies it explicitly.
	IsDefault *bool   `json:"is_default"`
	MenuSlug  *string `json:"menu_slug" db:"menu_slug"`
	CreatedBy *string `json:"created_by" db:"created_by->>'id'"`
	UpdatedBy *string `json:"updated_by" db:"updated_by->>'id'"`
	common.Pagination
	common.Sorting
}

type GetManyAppConfigurationsResponse struct {
	Meta common.ResponseMeta          `json:"meta"`
	Data []metamodel.AppConfiguration `json:"data"`
}
