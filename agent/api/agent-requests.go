package agentapi

import (
	agentmodel "go.proteos.ai/model/agent"
	"go.proteos.ai/model/common"
)

type CreateAgentRequest struct {
	Key          string                 `json:"key" validate:"required"`
	Name         string                 `json:"name" validate:"required"`
	ModuleSlug   string                 `json:"module_slug"`
	Description  string                 `json:"description"`
	SystemPrompt string                 `json:"system_prompt"`
	ModelConfig  agentmodel.ModelConfig `json:"model_config"`
	Skills       []string               `json:"skills"`
	Tools        []string               `json:"tools"`
	Subagents    []string               `json:"subagents"`
	McpServers   []string               `json:"mcp_servers"`
	Toolsets     []string               `json:"toolsets"`
	IsOrgDefault bool                   `json:"is_org_default"`
	HasWorkspace bool                   `json:"has_workspace"`
	HasMemory    bool                   `json:"has_memory"`
	// Runtime defaults to agentmodel.DefaultRuntime when omitted.
	Runtime agentmodel.Runtime `json:"runtime"`
	// VoiceStyle defaults to agentmodel.DefaultVoiceStyle when omitted.
	VoiceStyle agentmodel.VoiceStyle `json:"voice_style"`
	// VoiceConfig is how the agent sounds in a voice session; omitted, it sets
	// nothing of it.
	VoiceConfig agentmodel.VoiceConfig `json:"voice_config"`
	// Locale is a BCP-47 tag ("de", "de-AT"); omitted, the agent has none.
	Locale string `json:"locale"`
	// PhoneConfig is taken on the phone runtime only.
	PhoneConfig agentmodel.PhoneConfig `json:"phone_config"`
}

type UpdateAgentRequest struct {
	Name         *string                 `json:"name,omitempty"`
	ModuleSlug   *string                 `json:"module_slug,omitempty"`
	Description  *string                 `json:"description,omitempty"`
	SystemPrompt *string                 `json:"system_prompt,omitempty"`
	ModelConfig  *agentmodel.ModelConfig `json:"model_config,omitempty"`
	Skills       *[]string               `json:"skills,omitempty"`
	Tools        *[]string               `json:"tools,omitempty"`
	Subagents    *[]string               `json:"subagents,omitempty"`
	McpServers   *[]string               `json:"mcp_servers,omitempty"`
	Toolsets     *[]string               `json:"toolsets,omitempty"`
	IsOrgDefault *bool                   `json:"is_org_default,omitempty"`
	HasWorkspace *bool                   `json:"has_workspace,omitempty"`
	HasMemory    *bool                   `json:"has_memory,omitempty"`
	Runtime      *agentmodel.Runtime     `json:"runtime,omitempty"`
	VoiceStyle   *agentmodel.VoiceStyle  `json:"voice_style,omitempty"`
	// VoiceConfig replaces the agent's; omitted, it stays as it is.
	VoiceConfig *agentmodel.VoiceConfig `json:"voice_config,omitempty"`
	// Locale "" clears the agent's locale; omitted, it stays as it is.
	Locale *string `json:"locale,omitempty"`
	// PhoneConfig replaces the agent's; omitted, it stays as it is.
	PhoneConfig *agentmodel.PhoneConfig `json:"phone_config,omitempty"`
}

type GetManyAgentsQuery struct {
	Key          *string `json:"key" form:"key" db:"key"`
	Name         *string `json:"name" form:"name" db:"name"`
	ModuleSlug   *string `json:"module_slug" form:"module_slug" db:"module_slug"`
	NameContains *string `json:"name[contains]" form:"name[contains]" db:"name" op:"contains"`
	common.Pagination
	common.Sorting
}

type GetManyAgentsResponse struct {
	Meta common.ResponseMeta `json:"meta"`
	Data []agentmodel.Agent  `json:"data"`
}
