package agentapi

import (
	agentmodel "go.proteos.ai/model/agent"
	"go.proteos.ai/model/common"
	metamodel "go.proteos.ai/model/meta"
)

// UpsertAgentFlowRequest creates the agent flow when absent, otherwise fully
// replaces its definition (version is bumped server-side). Agent flows are
// module-deployed in v1, so the PUT upsert is their only write. ModuleSlug is
// preserved when empty, mirroring tool and toolset updates.
type UpsertAgentFlowRequest struct {
	Key          string                       `json:"key"`
	Name         string                       `json:"name" validate:"required"`
	ModuleSlug   string                       `json:"module_slug"`
	Description  string                       `json:"description"`
	Audience     agentmodel.AgentFlowAudience `json:"audience"`
	Priority     int                          `json:"priority"`
	IsOneTime    bool                         `json:"is_one_time"`
	IsOnboarding bool                         `json:"is_onboarding"`
	Variables    []metamodel.Attribute        `json:"variables"`
	Inputs       []string                     `json:"inputs"`
	Outputs      []string                     `json:"outputs"`
	StartStep    string                       `json:"start_step"`
	Phases       []agentmodel.AgentFlowPhase  `json:"phases"`
	Steps        []agentmodel.AgentFlowStep   `json:"steps"`
}

type GetManyAgentFlowsQuery struct {
	Key          *string `json:"key" form:"key" db:"key"`
	Name         *string `json:"name" form:"name" db:"name"`
	ModuleSlug   *string `json:"module_slug" form:"module_slug" db:"module_slug"`
	NameContains *string `json:"name[contains]" form:"name[contains]" db:"name" op:"contains"`
	common.Pagination
	common.Sorting
}

type GetManyAgentFlowsResponse struct {
	Meta common.ResponseMeta    `json:"meta"`
	Data []agentmodel.AgentFlow `json:"data"`
}

// GetAvailableAgentFlowsQuery narrows the caller's offered flows to the app
// they are in. Empty = no app context: only flows open to every app match.
type GetAvailableAgentFlowsQuery struct {
	AppSlug string `json:"app_slug" form:"app_slug"`
}

// GetOnboardingAgentFlowQuery names the apps installed in the org: the
// onboarding flow that covers most of them fits best.
type GetOnboardingAgentFlowQuery struct {
	AppSlugs []string `json:"app_slugs" form:"app_slugs"`
}

// GetOnboardingAgentFlowResponse is the onboarding flow that fits the caller
// best, or none (no fitting flow, or the caller already completed or
// cancelled an onboarding run in the org). OpenRunId is the caller's
// unfinished run of it, to resume instead of starting another.
type GetOnboardingAgentFlowResponse struct {
	Data      *agentmodel.AgentFlow `json:"data"`
	OpenRunId string                `json:"open_run_id"`
}

// GetAvailableAgentFlowsResponse lists the flows offered to the caller, highest
// priority first.
type GetAvailableAgentFlowsResponse struct {
	Data []agentmodel.AgentFlow `json:"data"`
}
