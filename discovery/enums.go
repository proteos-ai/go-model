// Package discoverymodel is the shared model of discovery-service: the
// evidence users send Proteos to show how they work — a screenshot with ink,
// a screen recording with ink-annotated frames, or written feedback. Evidence
// lives in the submitter's org; Proteos staff read it across orgs.
//
// It also holds discovery interviews: a definition an admin writes (an
// objective plus questions) and one interview per person who takes it,
// conducted by an agent.
package discoverymodel

// DiscoveryEvidenceKind is what the user sent.
type DiscoveryEvidenceKind string

const (
	DiscoveryEvidenceKindScreenshot DiscoveryEvidenceKind = "screenshot"
	DiscoveryEvidenceKindRecording  DiscoveryEvidenceKind = "recording"
	DiscoveryEvidenceKindFeedback   DiscoveryEvidenceKind = "feedback"
)

// DiscoveryEvidenceCategory is the user's own framing of why they sent it.
type DiscoveryEvidenceCategory string

const (
	DiscoveryEvidenceCategoryBug      DiscoveryEvidenceCategory = "bug"
	DiscoveryEvidenceCategoryIdea     DiscoveryEvidenceCategory = "idea"
	DiscoveryEvidenceCategoryQuestion DiscoveryEvidenceCategory = "question"
	DiscoveryEvidenceCategoryPraise   DiscoveryEvidenceCategory = "praise"
	DiscoveryEvidenceCategoryOther    DiscoveryEvidenceCategory = "other"
)

// DiscoveryEvidenceStatus is Proteos' review state. Only platform admins move
// it; the submitter never sees a status other than their own record's.
type DiscoveryEvidenceStatus string

const (
	DiscoveryEvidenceStatusNew      DiscoveryEvidenceStatus = "new"
	DiscoveryEvidenceStatusReviewed DiscoveryEvidenceStatus = "reviewed"
	DiscoveryEvidenceStatusArchived DiscoveryEvidenceStatus = "archived"
)

// DiscoveryEvidenceSource is which client captured it.
type DiscoveryEvidenceSource string

const (
	DiscoveryEvidenceSourceWeb       DiscoveryEvidenceSource = "web"
	DiscoveryEvidenceSourceExtension DiscoveryEvidenceSource = "extension"
)

// DiscoveryEvidenceEnrichmentStatus is the state of the background call that
// writes the title and category the sender no longer types. pending until the
// call ran (or was found unnecessary), then completed or failed.
type DiscoveryEvidenceEnrichmentStatus string

const (
	DiscoveryEvidenceEnrichmentStatusPending   DiscoveryEvidenceEnrichmentStatus = "pending"
	DiscoveryEvidenceEnrichmentStatusCompleted DiscoveryEvidenceEnrichmentStatus = "completed"
	DiscoveryEvidenceEnrichmentStatusFailed    DiscoveryEvidenceEnrichmentStatus = "failed"
)

// DiscoveryEvidenceFieldSource says who wrote a field: "" when it is empty or
// was never set, generated for the title and category the model wrote,
// narration for notes and frame comments drafted from what the sender said,
// user for anything a person typed or edited. A user value is never
// overwritten by a model.
type DiscoveryEvidenceFieldSource string

const (
	DiscoveryEvidenceFieldSourceNone      DiscoveryEvidenceFieldSource = ""
	DiscoveryEvidenceFieldSourceGenerated DiscoveryEvidenceFieldSource = "generated"
	DiscoveryEvidenceFieldSourceNarration DiscoveryEvidenceFieldSource = "narration"
	DiscoveryEvidenceFieldSourceUser      DiscoveryEvidenceFieldSource = "user"
)

// DiscoveryEvidenceNarrationStatus is where a narration job stands.
type DiscoveryEvidenceNarrationStatus string

const (
	DiscoveryEvidenceNarrationStatusTranscribing DiscoveryEvidenceNarrationStatus = "transcribing"
	DiscoveryEvidenceNarrationStatusDrafting     DiscoveryEvidenceNarrationStatus = "drafting"
	DiscoveryEvidenceNarrationStatusCompleted    DiscoveryEvidenceNarrationStatus = "completed"
	DiscoveryEvidenceNarrationStatusFailed       DiscoveryEvidenceNarrationStatus = "failed"
)

// DiscoveryInterviewDefinitionStatus is where an interview definition stands.
// A draft is being written; a published one can be taken; a closed one keeps
// its interviews readable, and nobody can start or continue.
type DiscoveryInterviewDefinitionStatus string

const (
	DiscoveryInterviewDefinitionStatusDraft     DiscoveryInterviewDefinitionStatus = "draft"
	DiscoveryInterviewDefinitionStatusPublished DiscoveryInterviewDefinitionStatus = "published"
	DiscoveryInterviewDefinitionStatusClosed    DiscoveryInterviewDefinitionStatus = "closed"
)

// DiscoveryInterviewAccess is who may take an interview: the people invited
// to it, or every member of the org.
type DiscoveryInterviewAccess string

const (
	DiscoveryInterviewAccessInvited      DiscoveryInterviewAccess = "invited"
	DiscoveryInterviewAccessOrganization DiscoveryInterviewAccess = "organization"
)

// DiscoveryInterviewProbing is how far the agent follows up on a question's
// answer.
type DiscoveryInterviewProbing string

const (
	DiscoveryInterviewProbingNone  DiscoveryInterviewProbing = "none"
	DiscoveryInterviewProbingLight DiscoveryInterviewProbing = "light"
	DiscoveryInterviewProbingDeep  DiscoveryInterviewProbing = "deep"
)

// DiscoveryInterviewGuideRule names one check of the guide check. The first
// five are about one question; too_many_questions and long_interview are
// about the guide as a whole.
type DiscoveryInterviewGuideRule string

const (
	DiscoveryInterviewGuideRuleDoubleBarreled   DiscoveryInterviewGuideRule = "double_barreled"
	DiscoveryInterviewGuideRuleLeading          DiscoveryInterviewGuideRule = "leading"
	DiscoveryInterviewGuideRuleHypothetical     DiscoveryInterviewGuideRule = "hypothetical"
	DiscoveryInterviewGuideRuleClosed           DiscoveryInterviewGuideRule = "closed"
	DiscoveryInterviewGuideRuleTooLong          DiscoveryInterviewGuideRule = "too_long"
	DiscoveryInterviewGuideRuleTooManyQuestions DiscoveryInterviewGuideRule = "too_many_questions"
	DiscoveryInterviewGuideRuleLongInterview    DiscoveryInterviewGuideRule = "long_interview"
)

// DiscoveryInterviewStatus is where one person's interview stands. An
// invitation is a row in invited.
type DiscoveryInterviewStatus string

const (
	DiscoveryInterviewStatusInvited    DiscoveryInterviewStatus = "invited"
	DiscoveryInterviewStatusInProgress DiscoveryInterviewStatus = "in_progress"
	DiscoveryInterviewStatusCompleted  DiscoveryInterviewStatus = "completed"
	DiscoveryInterviewStatusCancelled  DiscoveryInterviewStatus = "cancelled"
)

// DiscoveryInterviewMode is how the participant chose to talk, at start. ”
// until then.
type DiscoveryInterviewMode string

const (
	DiscoveryInterviewModeNone  DiscoveryInterviewMode = ""
	DiscoveryInterviewModeVoice DiscoveryInterviewMode = "voice"
	DiscoveryInterviewModeChat  DiscoveryInterviewMode = "chat"
)

// DiscoveryInterviewSynthesisStatus is the state of the job that turns a
// completed interview into its results. ” until the interview is completed.
type DiscoveryInterviewSynthesisStatus string

const (
	DiscoveryInterviewSynthesisStatusNone      DiscoveryInterviewSynthesisStatus = ""
	DiscoveryInterviewSynthesisStatusPending   DiscoveryInterviewSynthesisStatus = "pending"
	DiscoveryInterviewSynthesisStatusCompleted DiscoveryInterviewSynthesisStatus = "completed"
	DiscoveryInterviewSynthesisStatusFailed    DiscoveryInterviewSynthesisStatus = "failed"
)

// DiscoveryInterviewAnswerCoverage is how far the interview answered one
// question of its guide.
type DiscoveryInterviewAnswerCoverage string

const (
	DiscoveryInterviewAnswerCoverageCovered    DiscoveryInterviewAnswerCoverage = "covered"
	DiscoveryInterviewAnswerCoveragePartial    DiscoveryInterviewAnswerCoverage = "partial"
	DiscoveryInterviewAnswerCoverageNotCovered DiscoveryInterviewAnswerCoverage = "not_covered"
)

// DiscoveryInterviewSpeaker is who said a turn of the transcript.
type DiscoveryInterviewSpeaker string

const (
	DiscoveryInterviewSpeakerInterviewer DiscoveryInterviewSpeaker = "interviewer"
	DiscoveryInterviewSpeakerParticipant DiscoveryInterviewSpeaker = "participant"
)

// DiscoveryInterviewBlockedReason says why a person cannot take an interview
// right now. ” when they can.
type DiscoveryInterviewBlockedReason string

const (
	DiscoveryInterviewBlockedReasonNone         DiscoveryInterviewBlockedReason = ""
	DiscoveryInterviewBlockedReasonNotInvited   DiscoveryInterviewBlockedReason = "not_invited"
	DiscoveryInterviewBlockedReasonNotPublished DiscoveryInterviewBlockedReason = "not_published"
	DiscoveryInterviewBlockedReasonClosed       DiscoveryInterviewBlockedReason = "closed"
	DiscoveryInterviewBlockedReasonCompleted    DiscoveryInterviewBlockedReason = "completed"
)
