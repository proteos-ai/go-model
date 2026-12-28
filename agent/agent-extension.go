package agentmodel

import (
	"encoding/json"
	"fmt"
	"time"

	"go.proteos.ai/model/common"

	"golang.org/x/exp/slices"
)

// AgentExtensionAppliesWhen says when an extension adds its parts to the agents
// it names: always, in every session of those agents, or only in a session
// opened in an app whose configuration lists the extension
// (agent_extension_keys).
type AgentExtensionAppliesWhen string

const (
	AgentExtensionAppliesAlways AgentExtensionAppliesWhen = "always"
	AgentExtensionAppliesInApp  AgentExtensionAppliesWhen = "in_app"
)

var AgentExtensionAppliesWhens = []AgentExtensionAppliesWhen{AgentExtensionAppliesAlways, AgentExtensionAppliesInApp}

func (AgentExtensionAppliesWhen) Enum() []interface{} {
	enums := []interface{}{}
	for _, element := range AgentExtensionAppliesWhens {
		enums = append(enums, element)
	}
	return enums
}

func (appliesWhen *AgentExtensionAppliesWhen) UnmarshalJSON(byteArray []byte) error {
	if string(byteArray) == "null" {
		*appliesWhen = ""
		return nil
	}

	type _AgentExtensionAppliesWhen AgentExtensionAppliesWhen
	value := (*_AgentExtensionAppliesWhen)(appliesWhen)
	if err := json.Unmarshal(byteArray, value); err != nil {
		return err
	}
	if *appliesWhen == "" || slices.Contains(AgentExtensionAppliesWhens, *appliesWhen) {
		return nil
	}
	return fmt.Errorf("invalid applies_when: %s", *appliesWhen)
}

// AgentExtension adds skills, tools, toolsets and prompt text to the agents it
// names (AgentKeys) without changing them: a module extends an agent it does
// not own, an app makes an agent behave its way. The parts are merged into the
// agent's own; the prompt — the body of the prompt PromptKey names, then the
// inline Prompt — is a section at the end of the agent's system text. Keyed by
// (org_id, key).
type AgentExtension struct {
	OrgId       string                    `json:"org_id"`
	Key         string                    `json:"key" sortable:""`
	Name        string                    `json:"name" sortable:""`
	ModuleSlug  string                    `json:"module_slug" sortable:""`
	Description string                    `json:"description"`
	AgentKeys   []string                  `json:"agent_keys"`
	AppliesWhen AgentExtensionAppliesWhen `json:"applies_when"`
	Skills      []string                  `json:"skills"`
	Tools       []string                  `json:"tools"`
	Toolsets    []string                  `json:"toolsets"`
	PromptKey   string                    `json:"prompt_key"`
	Prompt      string                    `json:"prompt"`
	Version     int                       `json:"version"`
	CreatedAt   time.Time                 `json:"created_at" sortable:""`
	CreatedBy   common.UserRef            `json:"created_by"`
	UpdatedAt   time.Time                 `json:"updated_at" sortable:""`
	UpdatedBy   common.UserRef            `json:"updated_by"`
}
