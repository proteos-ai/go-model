package agentmodel

import (
	"time"

	"go.proteos.ai/model/common"
	metamodel "go.proteos.ai/model/meta"
)

// AgentFlow is a guided journey an agent walks a person through: steps grouped
// into phases, each phase run by one agent. A step tells its agent what to do
// or explain (Instructions), which variables to collect, which extra tools it
// gets and which pages to show, and lists the paths that lead on from it.
//
// Definitions are module-deployed and keyed by (org_id, key). A run keeps a
// copy of the definition it started with and finishes on it, so editing a flow
// only affects new runs. Steps, phases and paths are referenced by key; keys
// are stable once runs exist.
type AgentFlow struct {
	OrgId      string `json:"org_id"`
	Key        string `json:"key" sortable:""`
	Name       string `json:"name" sortable:""`
	ModuleSlug string `json:"module_slug" sortable:""`
	// Description is "when to use": what an agent reads to offer or start the
	// flow.
	Description string            `json:"description"`
	Audience    AgentFlowAudience `json:"audience"`
	// Priority orders flows offered to the same person, highest first.
	Priority int `json:"priority" sortable:""`
	// IsOneTime stops offering the flow to a person once they completed it.
	// False (the default) = repeatable.
	IsOneTime bool `json:"is_one_time"`
	// IsOnboarding marks the flow a person new to the org is led into on their
	// first sign-ins. An org has at most one per audience (the same profiles
	// and apps); the best fit for the person is picked (see
	// logic.BestOnboardingFlow).
	IsOnboarding bool `json:"is_onboarding"`
	// Variables are every value a run of this flow can know, declared once.
	// Steps collect them; instructions, briefs, page targets and path
	// conditions read them.
	Variables []metamodel.Attribute `json:"variables"`
	// Inputs / Outputs name the variables a calling flow may pass in and gets
	// back when this flow runs as a sub-flow (see AgentFlowCall).
	Inputs    []string         `json:"inputs"`
	Outputs   []string         `json:"outputs"`
	StartStep string           `json:"start_step"`
	Phases    []AgentFlowPhase `json:"phases"`
	Steps     []AgentFlowStep  `json:"steps"`
	Version   int              `json:"version"`
	CreatedAt time.Time        `json:"created_at" sortable:""`
	CreatedBy common.UserRef   `json:"created_by"`
	UpdatedAt time.Time        `json:"updated_at" sortable:""`
	UpdatedBy common.UserRef   `json:"updated_by"`
}

// AgentFlowAudience is who is offered the flow. Empty lists match everyone:
// no ProfileSlugs = every profile, no AppSlugs = every app (flows cross apps by
// default). Profile and app slugs are cross-service references, unvalidated and
// fail-open like AppConfiguration's.
type AgentFlowAudience struct {
	ProfileSlugs []string `json:"profile_slugs"`
	AppSlugs     []string `json:"app_slugs"`
}

// AgentFlowPhase names the agent that runs the steps of the phase, and what it
// receives when it takes over from the previous phase's agent.
type AgentFlowPhase struct {
	Key string `json:"key"`
	// AgentKey is empty for "the agent the person is already talking to".
	AgentKey string           `json:"agent_key"`
	Handoff  AgentFlowHandoff `json:"handoff"`
	// Window is the size the chat window takes on entering each step of the
	// phase.
	Window AgentFlowWindow `json:"window"`
}

// AgentFlowWindow is the size a flow sets the chat window to.
type AgentFlowWindow string

const (
	// AgentFlowWindowAuto leaves the window to the surface: normal size, and
	// compact while the flow points at something in the app.
	AgentFlowWindowAuto AgentFlowWindow = "auto"
	// AgentFlowWindowCompact shows the agent's text (or the voice orb) and the
	// step's paths only.
	AgentFlowWindowCompact AgentFlowWindow = "compact"
	// AgentFlowWindowNormal keeps the normal window; it never goes compact.
	AgentFlowWindowNormal    AgentFlowWindow = "normal"
	AgentFlowWindowMaximized AgentFlowWindow = "maximized"
	// AgentFlowWindowFullScreen puts the chat beside the workspace, for an
	// agent that has it; otherwise the window is maximized.
	AgentFlowWindowFullScreen AgentFlowWindow = "full_screen"
)

var AgentFlowWindows = []AgentFlowWindow{AgentFlowWindowAuto, AgentFlowWindowCompact, AgentFlowWindowNormal, AgentFlowWindowMaximized, AgentFlowWindowFullScreen}

// AgentFlowHandoff is what the agent entering a phase gets besides the run's
// variables and the steps visited so far.
type AgentFlowHandoff struct {
	History AgentFlowHandoffHistory `json:"history"`
	// Brief is the incoming agent's scoped task: a Liquid template over
	// variables, user and app.
	Brief string `json:"brief"`
}

// AgentFlowHandoffHistory is how much of the previous phase's conversation the
// incoming agent receives.
type AgentFlowHandoffHistory string

const (
	AgentFlowHandoffHistorySummary AgentFlowHandoffHistory = "summary"
	AgentFlowHandoffHistoryFull    AgentFlowHandoffHistory = "full"
	AgentFlowHandoffHistoryNone    AgentFlowHandoffHistory = "none"
)

var AgentFlowHandoffHistories = []AgentFlowHandoffHistory{AgentFlowHandoffHistorySummary, AgentFlowHandoffHistoryFull, AgentFlowHandoffHistoryNone}

// AgentFlowStep is one unit of guidance.
type AgentFlowStep struct {
	Key   string `json:"key"`
	Phase string `json:"phase"`
	Name  string `json:"name"`
	// Instructions is what the agent does or explains while the step is
	// active: a Liquid template over variables, user and app.
	Instructions string `json:"instructions"`
	// Narrate is what the person is told on entering the step, before the
	// agent has done anything: a Liquid template over variables, user and app.
	// The surface shows it as the step's opening message and the voice says
	// it; the agent is told it was said. A step with Narrate and no
	// Instructions narrates itself: entering it starts no turn of the agent.
	// "[n]" behind the words that name an element marks the n-th highlight of
	// the step's pages: the surface shows it with those words. The marker is
	// never said; the chat shows it as a quiet "(n)".
	Narrate string `json:"narrate,omitempty"`
	// Collects names the variables this step asks for. A step whose collected
	// variables are all set already is skipped.
	Collects []string `json:"collects"`
	// Tools are Tool or Toolset keys added to the agent's own tools while the
	// step is active.
	Tools []string            `json:"tools"`
	Pages []AgentFlowStepPage `json:"pages"`
	// CallFlow, when set, runs another flow as a sub-flow on entering the step;
	// when it ends, the step's Paths continue.
	CallFlow *AgentFlowCall  `json:"call_flow,omitempty"`
	Paths    []AgentFlowPath `json:"paths"`
}

// AgentFlowStepHighlight is an element of a step's page the step points at.
type AgentFlowStepHighlight struct {
	// Ref is a guide ref, as discover_elements returns them:
	// "testid:<data-testid>", "label:<accessible name>" or
	// "row:<grid label>/<position>".
	Ref string `json:"ref,omitempty"`
	// Prompt names the element in plain words ("the first company in the
	// list") for the app to find on the page, when there is no Ref or the Ref
	// is not on it. A step sets Ref, Prompt or both.
	Prompt string `json:"prompt,omitempty"`
	// Label is the text shown next to the element: a Liquid template over
	// variables, user and app.
	Label string `json:"label,omitempty"`
}

// AgentFlowCall runs a sub-flow and maps variables in and out of it.
type AgentFlowCall struct {
	AgentFlowKey string `json:"agent_flow_key"`
	// Inputs maps the sub-flow's input variable → this flow's variable.
	Inputs map[string]string `json:"inputs,omitempty"`
	// Outputs maps the sub-flow's output variable → this flow's variable.
	Outputs map[string]string `json:"outputs,omitempty"`
}

// AgentFlowStepPage is a page the step shows: what it is, and who opens and
// closes it.
type AgentFlowStepPage struct {
	Target AgentFlowPageTarget `json:"target"`
	Open   AgentFlowPageOpen   `json:"open"`
	Close  AgentFlowPageClose  `json:"close"`
	// Highlights are the elements of the page the step points at, in order.
	// The surface shows those the step's Narrate marks, with the words about
	// them; without a marker it highlights the first once the page shows it.
	// The agent points at the others.
	Highlights []AgentFlowStepHighlight `json:"highlights,omitempty"`
}

// AgentFlowPageTargetKind is what a page target opens: the subset of the web
// workspace's targets a flow may name.
type AgentFlowPageTargetKind string

const (
	AgentFlowPageTargetKindPage   AgentFlowPageTargetKind = "page"
	AgentFlowPageTargetKindList   AgentFlowPageTargetKind = "list"
	AgentFlowPageTargetKindRecord AgentFlowPageTargetKind = "record"
	// AgentFlowPageTargetKindRoute is any other page of the organization by
	// its path, such as the configuration ("config/entities").
	AgentFlowPageTargetKindRoute AgentFlowPageTargetKind = "route"
)

var AgentFlowPageTargetKinds = []AgentFlowPageTargetKind{AgentFlowPageTargetKindPage, AgentFlowPageTargetKindList, AgentFlowPageTargetKindRecord, AgentFlowPageTargetKindRoute}

// AgentFlowPageTarget is the Go side of the web's WorkspaceTarget for the kinds
// a flow opens, kind-discriminated. Every string value may be a Liquid template
// over variables; a target opens once every variable it names is set. Page and
// list slugs point at metadata-service and are not validated here.
type AgentFlowPageTarget struct {
	Kind AgentFlowPageTargetKind `json:"kind"`
	// kind=page
	PageSlug string            `json:"page_slug,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
	// kind=list
	ListSlug string `json:"list_slug,omitempty"`
	// kind=record. RecordId is absent for a create form.
	EntitySlug    string                  `json:"entity_slug,omitempty"`
	RecordId      string                  `json:"record_id,omitempty"`
	Mode          AgentFlowPageTargetMode `json:"mode,omitempty"`
	InitialValues map[string]string       `json:"initial_values,omitempty"`
	// kind=route: a path inside the organization, without the leading
	// "/org/<id>/", such as "config/entities" or "app/crm/page/pipeline".
	Path string `json:"path,omitempty"`
}

// AgentFlowPageTargetMode is how a record target opens.
type AgentFlowPageTargetMode string

const (
	AgentFlowPageTargetModeView   AgentFlowPageTargetMode = "view"
	AgentFlowPageTargetModeEdit   AgentFlowPageTargetMode = "edit"
	AgentFlowPageTargetModeCreate AgentFlowPageTargetMode = "create"
)

var AgentFlowPageTargetModes = []AgentFlowPageTargetMode{AgentFlowPageTargetModeView, AgentFlowPageTargetModeEdit, AgentFlowPageTargetModeCreate}

// AgentFlowPageOpen is who opens a step's page.
type AgentFlowPageOpen string

const (
	// AgentFlowPageOpenAuto: the web client opens it on step entry, without a
	// model call, as soon as every variable its target names is set.
	AgentFlowPageOpenAuto AgentFlowPageOpen = "auto"
	// AgentFlowPageOpenAgent: the agent is told the page is available and opens
	// it when it fits.
	AgentFlowPageOpenAgent AgentFlowPageOpen = "agent"
)

var AgentFlowPageOpens = []AgentFlowPageOpen{AgentFlowPageOpenAuto, AgentFlowPageOpenAgent}

// AgentFlowPageClose is who closes a step's page.
type AgentFlowPageClose string

const (
	// AgentFlowPageCloseAuto: closes when the step is left.
	AgentFlowPageCloseAuto AgentFlowPageClose = "auto"
	// AgentFlowPageCloseAgent: stays open when the step is left; the agent may
	// close it.
	AgentFlowPageCloseAgent AgentFlowPageClose = "agent"
	// AgentFlowPageCloseNever: stays open until the person closes it.
	AgentFlowPageCloseNever AgentFlowPageClose = "never"
)

var AgentFlowPageCloses = []AgentFlowPageClose{AgentFlowPageCloseAuto, AgentFlowPageCloseAgent, AgentFlowPageCloseNever}

// AgentFlowPath is one way out of a step. The step's paths are the only way to
// leave it, apart from pausing or exiting the flow.
type AgentFlowPath struct {
	Key string `json:"key"`
	// To is a step key, AgentFlowPathToEnd, or AgentFlowPathToFlowPrefix + a
	// flow key (hand the person forward to another flow, with no return).
	To string `json:"to"`
	// Label is the pill text; Description tells the agent when to take it.
	Label       string `json:"label"`
	Description string `json:"description"`
	// When gates the path: while false, it is not available. Fields are
	// variables.<key>, user.id, user.profile, user.roles and app. Nil = always.
	When *common.FilterGroup `json:"when,omitempty"`
	Mode AgentFlowPathMode   `json:"mode"`
}

const (
	// AgentFlowPathToEnd ends the flow, or returns from a sub-flow to its caller.
	AgentFlowPathToEnd = "end"
	// AgentFlowPathToFlowPrefix prefixes a flow key in To: hand forward.
	AgentFlowPathToFlowPrefix = "flow:"
)

// AgentFlowPathMode is who takes a path.
type AgentFlowPathMode string

const (
	// AgentFlowPathModeChoice: the person (a pill) or the agent
	// (agent_flow_take_path).
	AgentFlowPathModeChoice AgentFlowPathMode = "choice"
	// AgentFlowPathModeAuto: the system, when When holds; first match in list
	// order wins. Never shown, never chosen by the model.
	AgentFlowPathModeAuto AgentFlowPathMode = "auto"
)

var AgentFlowPathModes = []AgentFlowPathMode{AgentFlowPathModeChoice, AgentFlowPathModeAuto}

// WithDefaults fills the defaults a definition may leave out, so a stored
// flow states them: summary handoffs, auto-opened and auto-closed
// pages, choice paths, view-mode records, and empty (not nil) lists. The CLI applies it to both sides of a module diff, so an
// omitted default never reads as a change.
func (flow AgentFlow) WithDefaults() AgentFlow {
	flow.Audience.ProfileSlugs = nonNilStrings(flow.Audience.ProfileSlugs)
	flow.Audience.AppSlugs = nonNilStrings(flow.Audience.AppSlugs)
	if flow.Variables == nil {
		flow.Variables = []metamodel.Attribute{}
	}
	flow.Inputs = nonNilStrings(flow.Inputs)
	flow.Outputs = nonNilStrings(flow.Outputs)

	phases := make([]AgentFlowPhase, len(flow.Phases))
	for index, phase := range flow.Phases {
		if phase.Handoff.History == "" {
			phase.Handoff.History = AgentFlowHandoffHistorySummary
		}
		if phase.Window == "" {
			phase.Window = AgentFlowWindowAuto
		}
		phases[index] = phase
	}
	flow.Phases = phases

	steps := make([]AgentFlowStep, len(flow.Steps))
	for index, step := range flow.Steps {
		step.Collects = nonNilStrings(step.Collects)
		step.Tools = nonNilStrings(step.Tools)
		pages := make([]AgentFlowStepPage, len(step.Pages))
		for pageIndex, page := range step.Pages {
			if page.Open == "" {
				page.Open = AgentFlowPageOpenAuto
			}
			if page.Close == "" {
				page.Close = AgentFlowPageCloseAuto
			}
			if page.Target.Kind == AgentFlowPageTargetKindRecord && page.Target.Mode == "" {
				page.Target.Mode = AgentFlowPageTargetModeView
			}
			pages[pageIndex] = page
		}
		step.Pages = pages
		paths := make([]AgentFlowPath, len(step.Paths))
		for pathIndex, path := range step.Paths {
			if path.Mode == "" {
				path.Mode = AgentFlowPathModeChoice
			}
			paths[pathIndex] = path
		}
		step.Paths = paths
		steps[index] = step
	}
	flow.Steps = steps
	return flow
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
