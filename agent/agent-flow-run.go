package agentmodel

import (
	"encoding/json"
	"time"
)

// AgentFlowRun is one person's walk through an agent flow. It keeps a copy of
// every flow it entered, as that flow stood when the run first entered it, and
// finishes on those copies: editing a flow only affects runs that enter it
// later. Progress lives here, not in a session, so a paused run resumes in any
// session of the person.
//
// At most one open (active or paused) run exists per person and flow.
type AgentFlowRun struct {
	OrgId  string `json:"org_id"`
	Id     string `json:"id"`
	UserId string `json:"user_id"`
	// AgentFlowKey is the flow the run started: the bottom of the stack.
	AgentFlowKey string `json:"agent_flow_key" sortable:""`
	// SessionId is the session the run is guided in: where it started or last
	// resumed.
	SessionId string `json:"session_id"`
	// AppSlug is the app the person was in when the run started or last
	// resumed; path conditions read it as app.
	AppSlug string             `json:"app_slug"`
	Status  AgentFlowRunStatus `json:"status" sortable:""`
	// Flows are the copies of the flows the run entered, by key.
	Flows map[string]AgentFlow `json:"flows"`
	// Stack is the flows being walked: the started flow first, then each
	// sub-flow called from the step of the frame below it. The last frame is
	// the one whose step is active.
	Stack   []AgentFlowRunFrame `json:"stack"`
	History []AgentFlowRunVisit `json:"history"`
	// HandedForwardTo is the flow a completed run handed the person forward to
	// (a path to "flow:<key>"), empty otherwise.
	HandedForwardTo string `json:"handed_forward_to,omitempty"`
	// StatusReason is why the run was last paused or cancelled, as the agent
	// or the person gave it.
	StatusReason string `json:"status_reason,omitempty"`
	// Revision counts the run's saves; a save applies only to the revision it
	// read, so two moves at once cannot both apply.
	Revision    int        `json:"revision"`
	CreatedAt   time.Time  `json:"created_at" sortable:""`
	UpdatedAt   time.Time  `json:"updated_at" sortable:""`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// AgentFlowRunStatus is where a run stands.
type AgentFlowRunStatus string

const (
	AgentFlowRunStatusActive    AgentFlowRunStatus = "active"
	AgentFlowRunStatusPaused    AgentFlowRunStatus = "paused"
	AgentFlowRunStatusCompleted AgentFlowRunStatus = "completed"
	AgentFlowRunStatusCancelled AgentFlowRunStatus = "cancelled"
)

var AgentFlowRunStatuses = []AgentFlowRunStatus{AgentFlowRunStatusActive, AgentFlowRunStatusPaused, AgentFlowRunStatusCompleted, AgentFlowRunStatusCancelled}

// IsOpen reports whether the run can still go on: active or paused.
func (status AgentFlowRunStatus) IsOpen() bool {
	return status == AgentFlowRunStatusActive || status == AgentFlowRunStatusPaused
}

// AgentFlowRunFrame is one flow of the stack: where it stands and what it
// knows. Variables hold JSON values by variable key; an absent key is unset.
type AgentFlowRunFrame struct {
	AgentFlowKey string                     `json:"agent_flow_key"`
	StepKey      string                     `json:"step_key"`
	Variables    map[string]json.RawMessage `json:"variables"`
	// IsCalled is true once the active step's call_flow ran and returned, so
	// the step goes on with its paths instead of calling again.
	IsCalled bool `json:"is_called,omitempty"`
}

// AgentFlowRunActor is who moved a run on.
type AgentFlowRunActor string

const (
	// AgentFlowRunActorUser: the person, with a pill.
	AgentFlowRunActorUser AgentFlowRunActor = "user"
	// AgentFlowRunActorAgent: the agent, with agent_flow_take_path.
	AgentFlowRunActorAgent AgentFlowRunActor = "agent"
	// AgentFlowRunActorSystem: an auto path, a skipped step, or a sub-flow
	// call or return.
	AgentFlowRunActorSystem AgentFlowRunActor = "system"
)

// AgentFlowRunVisit is one stay on a step.
type AgentFlowRunVisit struct {
	AgentFlowKey string    `json:"agent_flow_key"`
	StepKey      string    `json:"step_key"`
	EnteredAt    time.Time `json:"entered_at"`
	// LeftAt, PathKey and By are set once the step is left: by which path,
	// taken by whom. PathKey is empty for a step left by calling a sub-flow.
	LeftAt  *time.Time        `json:"left_at,omitempty"`
	PathKey string            `json:"path_key,omitempty"`
	By      AgentFlowRunActor `json:"by,omitempty"`
}

// AgentFlowRunStep is the active step of a run as its agent and its surface
// see it: the instructions rendered, the variables it collects, the choice
// paths open now (the pills), and its pages.
type AgentFlowRunStep struct {
	AgentFlowKey  string `json:"agent_flow_key"`
	AgentFlowName string `json:"agent_flow_name"`
	StepKey       string `json:"step_key"`
	StepName      string `json:"step_name"`
	Instructions  string `json:"instructions"`
	// Narrate is the step's Narrate rendered: what the surface tells the
	// person on entering the step. It keeps the markers of its highlights
	// ("[n]"), which the surface takes out.
	Narrate string `json:"narrate,omitempty"`
	// Collects are the step's variables, set or not.
	Collects []AgentFlowRunVariable `json:"collects"`
	// Paths are the choice paths whose condition holds now.
	Paths []AgentFlowRunPath `json:"paths"`
	Pages []AgentFlowRunPage `json:"pages"`
	// Tools are the step's Tool and Toolset keys.
	Tools []string `json:"tools"`
	// Window is the size of the chat window its phase sets.
	Window AgentFlowWindow `json:"window"`
}

// AgentFlowRunVariable is a variable of the active step's flow.
type AgentFlowRunVariable struct {
	Key         string          `json:"key"`
	Description string          `json:"description,omitempty"`
	Type        string          `json:"type"`
	IsSet       bool            `json:"is_set"`
	Value       json.RawMessage `json:"value,omitempty"`
}

// AgentFlowRunPath is a choice path open now.
type AgentFlowRunPath struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	// LeadsTo is the step the run stops at when the path is taken now, when
	// that step narrates: the surface says it at the press, before the run's
	// answer. Absent on a run update no run operation made.
	LeadsTo *AgentFlowRunPathLeadsTo `json:"leads_to,omitempty"`
}

// AgentFlowRunPathLeadsTo is where an open path leads: the step the run would
// be on, named as the run update of that move names it (Visit,
// AgentFlowKey, StepKey), and that step's narrate, rendered. Highlights is
// how many highlights the step's pages hold: the numbers its narrate can mark.
type AgentFlowRunPathLeadsTo struct {
	Visit        int    `json:"visit"`
	AgentFlowKey string `json:"agent_flow_key"`
	StepKey      string `json:"step_key"`
	Narrate      string `json:"narrate"`
	Highlights   int    `json:"highlights"`
}

// AgentFlowRunPage is a page of the active step with its target rendered over
// the run's variables. IsReady is false while a variable the target names is
// unset: the page cannot open yet.
type AgentFlowRunPage struct {
	Target  AgentFlowPageTarget `json:"target"`
	Open    AgentFlowPageOpen   `json:"open"`
	Close   AgentFlowPageClose  `json:"close"`
	IsReady bool                `json:"is_ready"`
	// Highlights are the page's highlights with their labels rendered.
	Highlights []AgentFlowStepHighlight `json:"highlights"`
}

// AgentFlowRunUpdatedPayload is the agent_flow_run.updated event: written to
// the run's session whenever the run moves, so the surface can show the pills
// and open and close pages. Step is nil once the run is no longer active.
// OpenPages are the auto pages to open now; ClosePages the pages of the steps
// just left that close with them.
type AgentFlowRunUpdatedPayload struct {
	RunId        string             `json:"run_id"`
	AgentFlowKey string             `json:"agent_flow_key"`
	Status       AgentFlowRunStatus `json:"status"`
	Step         *AgentFlowRunStep  `json:"step,omitempty"`
	// Visit counts the steps the run has entered, this one included. It
	// changes when the run enters a step, even the one it was on, and stays
	// when it announces the same step again, such as after a saved variable.
	Visit      int                   `json:"visit"`
	OpenPages  []AgentFlowPageTarget `json:"open_pages"`
	ClosePages []AgentFlowPageTarget `json:"close_pages"`
	// HandedOffTo is set on the update written to the session a run leaves
	// when its next phase is another agent's: the session the run goes on in.
	// The surface moves the person there.
	HandedOffTo *AgentFlowRunHandoff `json:"handed_off_to,omitempty"`
}

func (AgentFlowRunUpdatedPayload) isEventPayload() {}

// AgentFlowRunHandoff is the session a run moved to, and its agent.
type AgentFlowRunHandoff struct {
	SessionId string `json:"session_id"`
	AgentKey  string `json:"agent_key"`
}

// AgentFlowRunPageFailedPayload is the agent_flow_run.page_failed event: the
// surface could not open an auto page of the active step. The agent reads it
// with the next turn; the step goes on.
type AgentFlowRunPageFailedPayload struct {
	RunId  string              `json:"run_id"`
	Target AgentFlowPageTarget `json:"target"`
	Reason string              `json:"reason"`
}

func (AgentFlowRunPageFailedPayload) isEventPayload() {}

// AgentFlowStartRequestedPayload is the agent_flow.start_requested event: the
// session's agent started a flow that begins with another agent (AgentKey),
// so the surface starts it in a fresh session of that agent.
type AgentFlowStartRequestedPayload struct {
	AgentFlowKey  string `json:"agent_flow_key"`
	AgentFlowName string `json:"agent_flow_name"`
	AgentKey      string `json:"agent_key"`
	// Inputs are the values the agent gave for the flow's inputs.
	Inputs map[string]json.RawMessage `json:"inputs,omitempty"`
}

func (AgentFlowStartRequestedPayload) isEventPayload() {}
