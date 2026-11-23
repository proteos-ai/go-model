package discoverymodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// DiscoveryInterview is one person's interview of a definition: the
// invitation (a row in invited), the conversation with the agent, and what
// the synthesis made of it. There is one row per definition, participant and
// is_preview: an author's preview sits beside their real interview.
//
// Guide and transcript are the bulky part and the private one: lists omit
// them, the detail carries them, and neither leaves through the participant
// door.
type DiscoveryInterview struct {
	Id           string         `json:"id"`
	OrgId        string         `json:"org_id"`
	DefinitionId string         `json:"definition_id"`
	Participant  common.UserRef `json:"participant"`
	// ParticipantName is the name the participant had when the row was
	// written; '' when unknown.
	ParticipantName string                   `json:"participant_name" sortable:""`
	Status          DiscoveryInterviewStatus `json:"status" sortable:""`
	Mode            DiscoveryInterviewMode   `json:"mode"`
	IsPreview       bool                     `json:"is_preview"`
	// SessionId is the agent session the interview runs in; AgentKey the agent
	// the definition named when the interview started.
	SessionId   string     `json:"session_id"`
	AgentKey    string     `json:"agent_key"`
	ConsentedAt *time.Time `json:"consented_at"`
	StartedAt   *time.Time `json:"started_at" sortable:""`
	CompletedAt *time.Time `json:"completed_at" sortable:""`
	// DurationSeconds is completed_at minus started_at; 0 until completed.
	DurationSeconds int                               `json:"duration_seconds"`
	SynthesisStatus DiscoveryInterviewSynthesisStatus `json:"synthesis_status"`
	Summary         string                            `json:"summary"`
	Learnings       []string                          `json:"learnings"`
	OpenQuestions   []string                          `json:"open_questions"`
	Answers         []DiscoveryInterviewAnswer        `json:"answers"`
	KnowledgeNodeId string                            `json:"knowledge_node_id"`
	Recordings      []DiscoveryInterviewRecording     `json:"recordings"`
	InvitedAt       time.Time                         `json:"invited_at" sortable:""`
	InvitedBy       common.UserRef                    `json:"invited_by"`
	CreatedAt       time.Time                         `json:"created_at" sortable:""`
	UpdatedAt       time.Time                         `json:"updated_at" sortable:""`

	// Guide is the definition as it was when the interview started; nil until
	// then and in lists.
	Guide *DiscoveryInterviewGuide `json:"guide,omitempty"`
	// Transcript is nil in lists (omitted on the wire) and a list, possibly
	// empty, on the detail.
	Transcript []DiscoveryInterviewTranscriptTurn `json:"transcript,omitzero"`
}

// DiscoveryInterviewGuide is the snapshot of a definition an interview was
// conducted from: what the agent was told.
type DiscoveryInterviewGuide struct {
	Title                   string                       `json:"title"`
	Objective               string                       `json:"objective"`
	Background              string                       `json:"background"`
	ExpectedDurationMinutes int                          `json:"expected_duration_minutes"`
	Language                string                       `json:"language"`
	Questions               []DiscoveryInterviewQuestion `json:"questions"`
}

// DiscoveryInterviewTranscriptTurn is one thing one side said. start_ms and
// end_ms are ms since the voice session started; 0 for a chat turn.
type DiscoveryInterviewTranscriptTurn struct {
	Speaker DiscoveryInterviewSpeaker `json:"speaker"`
	Text    string                    `json:"text"`
	At      time.Time                 `json:"at"`
	StartMs int                       `json:"start_ms"`
	EndMs   int                       `json:"end_ms"`
}

// DiscoveryInterviewAnswer is what the interview brought out for one question
// of its guide. Quotes are the participant's own words, verbatim.
type DiscoveryInterviewAnswer struct {
	QuestionId string                           `json:"question_id"`
	Coverage   DiscoveryInterviewAnswerCoverage `json:"coverage"`
	Answer     string                           `json:"answer"`
	Quotes     []string                         `json:"quotes"`
}

// DiscoveryInterviewRecording is the audio of one voice session of the
// interview, copied into storage-service after the call.
type DiscoveryInterviewRecording struct {
	VoiceSessionId string `json:"voice_session_id"`
	FileId         string `json:"file_id"`
	MimeType       string `json:"mime_type"`
	DurationMs     int    `json:"duration_ms"`
	SizeBytes      int64  `json:"size_bytes"`
}

// DiscoveryInterviewEventPayload is what rides the bus for an interview's
// lifecycle (discovery_interview.events): which interview, of which
// definition, whose, and where it stands. What the participant said and what
// the synthesis made of it are not part of it.
type DiscoveryInterviewEventPayload struct {
	Id              string                            `json:"id"`
	OrgId           string                            `json:"org_id"`
	DefinitionId    string                            `json:"definition_id"`
	Participant     common.UserRef                    `json:"participant"`
	Status          DiscoveryInterviewStatus          `json:"status"`
	Mode            DiscoveryInterviewMode            `json:"mode"`
	IsPreview       bool                              `json:"is_preview"`
	SessionId       string                            `json:"session_id"`
	SynthesisStatus DiscoveryInterviewSynthesisStatus `json:"synthesis_status"`
	KnowledgeNodeId string                            `json:"knowledge_node_id"`
}
