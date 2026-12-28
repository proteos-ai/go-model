package agentapi

import (
	agentmodel "go.proteos.ai/model/agent"
	"go.proteos.ai/model/common"
)

// UpsertAgentExtensionRequest creates the extension or replaces it whole (the
// key comes from the path). AppliesWhen defaults to always. The agents, skills,
// tools, toolsets and prompt it names must exist.
type UpsertAgentExtensionRequest struct {
	Name        string                               `json:"name" validate:"required"`
	ModuleSlug  string                               `json:"module_slug"`
	Description string                               `json:"description"`
	AgentKeys   []string                             `json:"agent_keys" validate:"required,min=1"`
	AppliesWhen agentmodel.AgentExtensionAppliesWhen `json:"applies_when"`
	Skills      []string                             `json:"skills"`
	Tools       []string                             `json:"tools"`
	Toolsets    []string                             `json:"toolsets"`
	PromptKey   string                               `json:"prompt_key"`
	Prompt      string                               `json:"prompt"`
}

type GetManyAgentExtensionsQuery struct {
	Key          *string `json:"key" form:"key" db:"key"`
	Name         *string `json:"name" form:"name" db:"name"`
	ModuleSlug   *string `json:"module_slug" form:"module_slug" db:"module_slug"`
	NameContains *string `json:"name[contains]" form:"name[contains]" db:"name" op:"contains"`
	AppliesWhen  *string `json:"applies_when" form:"applies_when" db:"applies_when"`
	common.Pagination
	common.Sorting
}

type GetManyAgentExtensionsResponse struct {
	Meta common.ResponseMeta         `json:"meta"`
	Data []agentmodel.AgentExtension `json:"data"`
}
