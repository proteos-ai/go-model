package discoverymodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// DiscoveryInterviewDefinition is an interview an admin wrote for an agent to
// conduct: what the participant is told (title, description, expected
// duration), what the agent is told (objective, background, questions), which
// agent conducts it and who may take it. Owned by its creator.
//
// Questions, objective, background, agent_key and language are editable only
// while the definition is a draft: every interview of a published definition
// is conducted from the same guide.
//
// interview_counts and guide_findings are derived on read and never stored.
// Lists carry the counts and omit the findings.
type DiscoveryInterviewDefinition struct {
	Id                      string                       `json:"id"`
	OrgId                   string                       `json:"org_id"`
	Title                   string                       `json:"title" sortable:""`
	Description             string                       `json:"description"`
	ExpectedDurationMinutes int                          `json:"expected_duration_minutes"`
	Objective               string                       `json:"objective"`
	Background              string                       `json:"background"`
	Questions               []DiscoveryInterviewQuestion `json:"questions"`
	AgentKey                string                       `json:"agent_key"`
	// AgentName and AgentRuntime are what agent-service said about agent_key
	// when the definition was created, when its agent_key last changed, and
	// when it was published. '' when the agent could not be read then.
	AgentName    string `json:"agent_name"`
	AgentRuntime string `json:"agent_runtime"`
	// Language is '' for the participant's own language, otherwise a name such
	// as "German".
	Language string                   `json:"language"`
	Access   DiscoveryInterviewAccess `json:"access"`
	// SpaceSlug is the knowledge space result nodes are written to; '' writes
	// no node.
	SpaceSlug       string                             `json:"space_slug"`
	Status          DiscoveryInterviewDefinitionStatus `json:"status" sortable:""`
	PublishedAt     *time.Time                         `json:"published_at"`
	ClosedAt        *time.Time                         `json:"closed_at"`
	InterviewCounts DiscoveryInterviewCounts           `json:"interview_counts"`
	// GuideFindings is nil in lists (omitted on the wire) and a list, possibly
	// empty, on the detail.
	GuideFindings []DiscoveryInterviewGuideFinding `json:"guide_findings,omitzero"`
	CreatedAt     time.Time                        `json:"created_at" sortable:""`
	CreatedBy     common.UserRef                   `json:"created_by"`
	UpdatedAt     time.Time                        `json:"updated_at" sortable:""`
	UpdatedBy     common.UserRef                   `json:"updated_by"`
}

// DiscoveryInterviewQuestion is one question of the guide. The text is what
// the agent asks; intent and follow_up_guidance are for the agent only.
// Position is the server's, from the order the questions were sent in.
type DiscoveryInterviewQuestion struct {
	Id               string                    `json:"id"`
	Position         int                       `json:"position"`
	Text             string                    `json:"text"`
	Intent           string                    `json:"intent"`
	FollowUpGuidance string                    `json:"follow_up_guidance"`
	Probing          DiscoveryInterviewProbing `json:"probing"`
	IsRequired       bool                      `json:"is_required"`
}

// DiscoveryInterviewCounts is how many interviews of a definition stand in
// each status that matters to its author. Previews are not counted.
type DiscoveryInterviewCounts struct {
	Invited    int `json:"invited"`
	InProgress int `json:"in_progress"`
	Completed  int `json:"completed"`
}

// DiscoveryInterviewGuideFinding is one thing the guide check noticed. It
// never blocks publishing. question_id is ” for a finding about the guide as
// a whole; message is one sentence telling the author what to change.
type DiscoveryInterviewGuideFinding struct {
	QuestionId string                      `json:"question_id"`
	Rule       DiscoveryInterviewGuideRule `json:"rule"`
	Message    string                      `json:"message"`
}
