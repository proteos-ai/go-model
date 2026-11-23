package discoveryapi

import (
	"time"

	"go.proteos.ai/model/common"
	discoverymodel "go.proteos.ai/model/discovery"
)

// CreateDiscoveryInterviewDefinitionRequest creates an interview definition
// as a draft (POST /discovery/v1/interview-definitions). Only the title is
// required: expected_duration_minutes falls back to 15, agent_key to
// interviewer, access to invited. An objective and at least one question are
// needed to publish, not to save.
type CreateDiscoveryInterviewDefinitionRequest struct {
	Title                   string                                  `json:"title" validate:"required,max=200"`
	Description             string                                  `json:"description" validate:"max=2000"`
	ExpectedDurationMinutes *int                                    `json:"expected_duration_minutes,omitempty" validate:"omitempty,min=1,max=120"`
	Objective               string                                  `json:"objective" validate:"max=4000"`
	Background              string                                  `json:"background" validate:"max=8000"`
	Questions               []DiscoveryInterviewQuestionRequest     `json:"questions" validate:"max=20,dive"`
	AgentKey                string                                  `json:"agent_key" validate:"max=100"`
	Language                string                                  `json:"language" validate:"max=64"`
	Access                  discoverymodel.DiscoveryInterviewAccess `json:"access" validate:"omitempty,oneof=invited organization"`
	SpaceSlug               string                                  `json:"space_slug" validate:"max=100"`
}

// DiscoveryInterviewQuestionRequest is one question as the author sends it.
// An id the server is sent is kept, so a question keeps its identity across
// edits and reorders; an entry without one gets a new id. Position is
// assigned by the server from the array order. probing falls back to light
// and is_required to true.
type DiscoveryInterviewQuestionRequest struct {
	Id               string                                   `json:"id" validate:"max=64"`
	Text             string                                   `json:"text" validate:"required,max=1000"`
	Intent           string                                   `json:"intent" validate:"max=1000"`
	FollowUpGuidance string                                   `json:"follow_up_guidance" validate:"max=1000"`
	Probing          discoverymodel.DiscoveryInterviewProbing `json:"probing" validate:"omitempty,oneof=none light deep"`
	IsRequired       *bool                                    `json:"is_required,omitempty"`
}

// UpdateDiscoveryInterviewDefinitionRequest is the partial edit
// (PATCH /discovery/v1/interview-definitions/:id): any create field, all
// optional. questions replaces the whole list. Questions, objective,
// background, agent_key and language can be changed only while the definition
// is a draft (409 discovery_interview_definition_not_draft); the rest always.
type UpdateDiscoveryInterviewDefinitionRequest struct {
	Title                   *string                                  `json:"title,omitempty" validate:"omitempty,max=200"`
	Description             *string                                  `json:"description,omitempty" validate:"omitempty,max=2000"`
	ExpectedDurationMinutes *int                                     `json:"expected_duration_minutes,omitempty" validate:"omitempty,min=1,max=120"`
	Objective               *string                                  `json:"objective,omitempty" validate:"omitempty,max=4000"`
	Background              *string                                  `json:"background,omitempty" validate:"omitempty,max=8000"`
	Questions               *[]DiscoveryInterviewQuestionRequest     `json:"questions,omitempty" validate:"omitempty,max=20,dive"`
	AgentKey                *string                                  `json:"agent_key,omitempty" validate:"omitempty,max=100"`
	Language                *string                                  `json:"language,omitempty" validate:"omitempty,max=64"`
	Access                  *discoverymodel.DiscoveryInterviewAccess `json:"access,omitempty" validate:"omitempty,oneof=invited organization"`
	SpaceSlug               *string                                  `json:"space_slug,omitempty" validate:"omitempty,max=100"`
}

// GetManyDiscoveryInterviewDefinitionsQuery lists the definitions the caller
// may see (own rows under a scoped grant, every row of the org under the
// unscoped read).
type GetManyDiscoveryInterviewDefinitionsQuery struct {
	Status *string `json:"status" form:"status" validate:"omitempty,oneof=draft published closed"`
	common.Pagination
	common.Sorting
}

type GetManyDiscoveryInterviewDefinitionsResponse struct {
	Meta common.ResponseMeta                           `json:"meta"`
	Data []discoverymodel.DiscoveryInterviewDefinition `json:"data"`
}

// CreateDiscoveryInterviewsRequest invites people to a definition
// (POST /discovery/v1/interview-definitions/:id/interviews). A person who
// already has an interview keeps it unchanged.
type CreateDiscoveryInterviewsRequest struct {
	UserIds []string `json:"user_ids" validate:"required,min=1,max=100,dive,required,max=64"`
}

type CreateDiscoveryInterviewsResponse struct {
	Data []discoverymodel.DiscoveryInterview `json:"data"`
}

// GetManyDiscoveryInterviewsQuery lists the interviews of one definition
// (GET /discovery/v1/interviews). is_preview falls back to false: previews
// are listed only when asked for.
type GetManyDiscoveryInterviewsQuery struct {
	DefinitionId string  `json:"definition_id" form:"definition_id" validate:"required,max=64"`
	Status       *string `json:"status" form:"status" validate:"omitempty,oneof=invited in_progress completed cancelled"`
	IsPreview    *bool   `json:"is_preview" form:"is_preview"`
	common.Pagination
	common.Sorting
}

type GetManyDiscoveryInterviewsResponse struct {
	Meta common.ResponseMeta                 `json:"meta"`
	Data []discoverymodel.DiscoveryInterview `json:"data"`
}

// DiscoveryInterviewDownloadUrlResponse is a presigned storage-service URL
// for one of an interview's recordings.
type DiscoveryInterviewDownloadUrlResponse struct {
	Url       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

// StartDiscoveryInterviewParticipationRequest creates or resumes the caller's
// interview (POST /discovery/v1/interview-definitions/:id/participation/start).
// has_consented must be true; the domain says so, not a tag, because a bool
// that is false and one that is missing look the same to the validator.
type StartDiscoveryInterviewParticipationRequest struct {
	Mode         discoverymodel.DiscoveryInterviewMode `json:"mode" validate:"required,oneof=voice chat"`
	HasConsented bool                                  `json:"has_consented"`
	IsPreview    bool                                  `json:"is_preview"`
}

// CompleteDiscoveryInterviewRequest is the empty body of
// POST /discovery/v1/interviews/:id/complete.
type CompleteDiscoveryInterviewRequest struct{}

// DiscoveryInterviewParticipation is everything the participant door says:
// what the participant is told about the definition, whether they can take
// the interview, and their own interview when there is one. The objective,
// the background, the questions, the answers and the transcript are not part
// of it.
type DiscoveryInterviewParticipation struct {
	Definition     DiscoveryInterviewParticipationDefinition      `json:"definition"`
	CanParticipate bool                                           `json:"can_participate"`
	BlockedReason  discoverymodel.DiscoveryInterviewBlockedReason `json:"blocked_reason"`
	Interview      *DiscoveryInterviewParticipationInterview      `json:"interview"`
}

// DiscoveryInterviewParticipationDefinition is the definition as a
// participant sees it. requested_by is the definition's created_by.
type DiscoveryInterviewParticipationDefinition struct {
	Id                      string                                            `json:"id"`
	Title                   string                                            `json:"title"`
	Description             string                                            `json:"description"`
	ExpectedDurationMinutes int                                               `json:"expected_duration_minutes"`
	Status                  discoverymodel.DiscoveryInterviewDefinitionStatus `json:"status"`
	Access                  discoverymodel.DiscoveryInterviewAccess           `json:"access"`
	AgentKey                string                                            `json:"agent_key"`
	AgentName               string                                            `json:"agent_name"`
	AgentRuntime            string                                            `json:"agent_runtime"`
	QuestionCount           int                                               `json:"question_count"`
	RequestedBy             common.UserRef                                    `json:"requested_by"`
}

// DiscoveryInterviewParticipationInterview is the participant's own interview.
type DiscoveryInterviewParticipationInterview struct {
	Id              string                                           `json:"id"`
	Status          discoverymodel.DiscoveryInterviewStatus          `json:"status"`
	Mode            discoverymodel.DiscoveryInterviewMode            `json:"mode"`
	IsPreview       bool                                             `json:"is_preview"`
	SessionId       string                                           `json:"session_id"`
	AgentKey        string                                           `json:"agent_key"`
	StartedAt       *time.Time                                       `json:"started_at"`
	CompletedAt     *time.Time                                       `json:"completed_at"`
	SynthesisStatus discoverymodel.DiscoveryInterviewSynthesisStatus `json:"synthesis_status"`
	Summary         string                                           `json:"summary"`
	Learnings       []string                                         `json:"learnings"`
	// GuideContext is the interview guide as the session's agent is given it:
	// the model-only context of the first message the agent reads. Only the
	// answer of a start carries it. The participant's page sends it with the
	// first spoken request or typed message when the session's log does not
	// hold it yet (an interview that started by voice).
	GuideContext string `json:"guide_context,omitempty"`
}
