package agentmodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// Agent is a configured persona: a system prompt + model config + the skills,
// tools, sub-agents, MCP servers and toolsets it can use. All references are by
// key — SystemPrompt is a Prompt key, Skills/Tools/Subagents/McpServers/Toolsets
// are Skill/Tool/Agent/McpServer/Toolset keys — and keys are immutable so
// references survive renames. Sub-agents are surfaced to the model as
// agents-as-tools. McpServers attach the whole server: every tool the server
// exposes becomes available to the agent (vs a kind=mcp Tool, which binds a
// single tool). Toolsets attach a tool group as one unit: a platform toolset
// expands into every tool of that mcp-service mount, a custom toolset into its
// member Tool rows. Keyed by (org_id, key).
type Agent struct {
	OrgId        string      `json:"org_id"`
	Key          string      `json:"key" sortable:""`
	Name         string      `json:"name" sortable:""`
	ModuleSlug   string      `json:"module_slug" sortable:""`
	Description  string      `json:"description"`
	SystemPrompt string      `json:"system_prompt"`
	ModelConfig  ModelConfig `json:"model_config"`
	Skills       []string    `json:"skills"`
	Tools        []string    `json:"tools"`
	Subagents    []string    `json:"subagents"`
	McpServers   []string    `json:"mcp_servers"`
	Toolsets     []string    `json:"toolsets"`
	// IsOrgDefault marks the single agent surfaced by default for the org (e.g. the
	// Ask Ava assistant). At most one agent per org may carry it.
	IsOrgDefault bool `json:"is_org_default"`
	// HasWorkspace marks an agent that runs beside the tabbed workspace in the web
	// app. The service appends the workspace-mode section (tab client tools, app
	// context, how to work) to the system prompt it syncs to the provider, and the
	// web client advertises the tab tools to it instead of plain navigation.
	HasWorkspace bool `json:"has_workspace"`
	// HasMemory marks an agent that remembers the person it works with across
	// sessions. The service attaches the memory toolset, appends the memory section
	// to the system prompt it syncs to the provider, loads the person's memory into
	// the first message of each session they own, and records where each of their
	// sessions left off. Notes live in the person's own knowledge space.
	HasMemory bool `json:"has_memory"`
	// VoiceStyle is when the agent's voice speaks in a voice session (see
	// VoiceStyle).
	VoiceStyle VoiceStyle `json:"voice_style"`
	// VoiceConfig is how the agent sounds in a voice session (see VoiceConfig);
	// empty on an agent that sets nothing of it.
	VoiceConfig VoiceConfig `json:"voice_config"`
	// Locale is the locale of this agent's sessions that are created without
	// one of their own (see Session.Locale); "" when the agent has none.
	Locale string `json:"locale"`
	// PhoneConfig is how an agent on the phone runtime takes calls; empty on
	// every other runtime.
	PhoneConfig PhoneConfig `json:"phone_config"`
	// Runtime is what runs this agent's sessions (see Runtime). A session keeps
	// the runtime the agent had when the session was created.
	Runtime   Runtime        `json:"runtime"`
	Version   int            `json:"version"`
	CreatedAt time.Time      `json:"created_at" sortable:""`
	CreatedBy common.UserRef `json:"created_by"`
	UpdatedAt time.Time      `json:"updated_at" sortable:""`
	UpdatedBy common.UserRef `json:"updated_by"`
}
