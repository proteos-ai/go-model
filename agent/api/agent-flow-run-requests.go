package agentapi

import (
	"encoding/json"

	agentmodel "go.proteos.ai/model/agent"
)

// StartAgentFlowRunRequest starts a flow for the caller in one of their
// sessions. Starting a flow the caller has an open run of resumes that run.
type StartAgentFlowRunRequest struct {
	AgentFlowKey string `json:"agent_flow_key" validate:"required"`
	SessionId    string `json:"session_id" validate:"required"`
	AppSlug      string `json:"app_slug"`
	// Inputs are values for the flow's inputs, by variable key.
	Inputs map[string]json.RawMessage `json:"inputs,omitempty"`
	// Context is model-only text the surface gives the agent ahead of the
	// first step, such as the app context of a fresh session.
	Context string `json:"context,omitempty"`
}

// ResumeAgentFlowRunRequest resumes a paused run in a session of the caller.
type ResumeAgentFlowRunRequest struct {
	SessionId string `json:"session_id" validate:"required"`
	AppSlug   string `json:"app_slug"`
	// Context is model-only text the surface gives the agent ahead of the
	// step (see StartAgentFlowRunRequest).
	Context string `json:"context,omitempty"`
}

// StopAgentFlowRunRequest pauses or exits a run.
type StopAgentFlowRunRequest struct {
	Reason string `json:"reason"`
}

// ReportAgentFlowPageFailedRequest reports an auto page of the run's active
// step the surface could not open.
type ReportAgentFlowPageFailedRequest struct {
	Target agentmodel.AgentFlowPageTarget `json:"target"`
	Reason string                         `json:"reason" validate:"required"`
}

// GetManyAgentFlowRunsQuery lists the caller's runs. Status is a
// comma-separated list of statuses.
type GetManyAgentFlowRunsQuery struct {
	Status       string `form:"status"`
	AgentFlowKey string `form:"agent_flow_key"`
	SessionId    string `form:"session_id"`
}

type GetManyAgentFlowRunsResponse struct {
	Data []agentmodel.AgentFlowRun `json:"data"`
}
