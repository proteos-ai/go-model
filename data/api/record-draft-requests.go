package dataapi

import (
	"time"

	"go.proteos.ai/model/common"
	datamodel "go.proteos.ai/model/data"
)

// CreateRecordDraftRequest proposes one or many writes of one intent.
// EntitySlug is the entity of every item that names none; it may be left out
// when every item carries its own entity_slug (it then becomes the first
// item's). Items missing a transaction_id get the 1-based index as a string.
// Source is free-form provenance the caller knows (agent_key, session_id,
// execution_id); SourceType is what kind of process proposes it (optional,
// empty = not known). The acting user is stamped as created_by regardless.
type CreateRecordDraftRequest struct {
	EntitySlug string                          `json:"entity_slug"`
	Intent     datamodel.RecordDraftIntent     `json:"intent"`
	Items      []datamodel.RecordDraftItem     `json:"items"`
	Summary    string                          `json:"summary"`
	Source     map[string]any                  `json:"source,omitempty"`
	SourceType datamodel.RecordDraftSourceType `json:"source_type,omitempty"`
}

// ApproveRecordDraftRequest: Items absent = apply the draft's items as they
// stand (the proposal plus any saved edits); present = save them first as the
// reviewer's edit (values changed, fields removed or added, rows dropped or
// added), then apply them. The server derives approved vs
// approved_with_changes from the diff against the proposer's latest version —
// the caller never names the outcome. ExpectedUpdatedAt is the updated_at the
// reviewer last saw: a draft that moved on since fails with 409
// record_draft_conflict instead of applying what they never saw.
//
// TransactionIds and Attributes SCOPE the approve: only those items, and of
// them only those attributes, are applied; everything else stays proposed.
// Without either the whole draft is applied, as before. See
// RecordDraftScope.
type ApproveRecordDraftRequest struct {
	Items             []datamodel.RecordDraftItem `json:"items,omitempty"`
	ExpectedUpdatedAt *time.Time                  `json:"expected_updated_at,omitempty"`
	RecordDraftScope
}

// RecordDraftScope narrows an approve or a reject to part of a draft.
// TransactionIds picks the items (absent = every undecided item);
// Attributes picks the attributes of those items (absent = all of them). An
// item that would create a record is accepted whole — naming attributes for
// it fails with 400 record_draft_scope_invalid.
type RecordDraftScope struct {
	TransactionIds []string `json:"transaction_ids,omitempty"`
	Attributes     []string `json:"attributes,omitempty"`
}

// IsEmpty reports whether the scope narrows nothing — the whole draft.
func (scope RecordDraftScope) IsEmpty() bool {
	return len(scope.TransactionIds) == 0 && len(scope.Attributes) == 0
}

// UpdateRecordDraftRequest replaces a PROPOSED draft's items — the complete
// set, like a PUT: an item left out is dropped, an item without a
// transaction_id is added (the server gives it a fresh one). Kind says who is
// speaking: `revised` (the proposer changing its proposal) or `edited` (a
// reviewer). Summary is optional (absent keeps it). ExpectedUpdatedAt is the
// updated_at the editor last saw: a draft that has moved on since fails with
// 409 record_draft_conflict instead of being overwritten; omit for last write
// wins.
type UpdateRecordDraftRequest struct {
	Items             []datamodel.RecordDraftItem      `json:"items"`
	Summary           *string                          `json:"summary,omitempty"`
	Kind              datamodel.RecordDraftVersionKind `json:"kind"`
	ExpectedUpdatedAt *time.Time                       `json:"expected_updated_at,omitempty"`
}

// GetRecordDraftVersionsResponse is a draft's history, oldest first, and
// what the reviewers changed so far: the current items diffed against the
// proposer's latest version (the same diff an approve would store).
type GetRecordDraftVersionsResponse struct {
	Data    []datamodel.RecordDraftVersion `json:"data"`
	Changes []datamodel.RecordDraftChange  `json:"changes"`
}

// RejectRecordDraftRequest: an optional reason, kept on the draft for the
// proposer to learn from. TransactionIds and Attributes scope the reject
// (RecordDraftScope); without either everything still undecided is declined.
// ExpectedUpdatedAt is the updated_at the reviewer last saw: a draft that
// moved on since fails with 409 record_draft_conflict instead of declining
// what they never saw; omit it to decline the draft as it is now.
type RejectRecordDraftRequest struct {
	Reason            string     `json:"reason,omitempty"`
	ExpectedUpdatedAt *time.Time `json:"expected_updated_at,omitempty"`
	RecordDraftScope
}

// GetRecordDraftProposedValuesQuery reads what proposed drafts would write to
// one entity's records. RecordIds (comma-separated, at most
// MaxProposedValueRecordIds) narrows to those records; values of records a
// draft would create are returned either way.
//
// SourceTypes (comma-separated) keeps only drafts of those source types;
// not_set matches drafts without one. EnrichmentRunIds and ResearchRunIds
// (comma-separated, at most MaxProposedValueRunIds together) keep only drafts
// those runs proposed (source.enrichment_run_id / source.research_run_id) —
// either list matching is enough. Empty keeps every draft.
type GetRecordDraftProposedValuesQuery struct {
	EntitySlug       string `json:"entity_slug" form:"entity_slug"`
	RecordIds        string `json:"record_ids" form:"record_ids"`
	SourceTypes      string `json:"source_types" form:"source_types"`
	EnrichmentRunIds string `json:"enrichment_run_ids" form:"enrichment_run_ids"`
	ResearchRunIds   string `json:"research_run_ids" form:"research_run_ids"`
}

// MaxProposedValueRunIds bounds the run ids one proposed-values read names.
const MaxProposedValueRunIds = 100

// MaxProposedValueRecordIds bounds one proposed-values read — a table asks
// for the rows it shows.
const MaxProposedValueRecordIds = 200

type GetRecordDraftProposedValuesResponse struct {
	Data []datamodel.RecordDraftProposedValue `json:"data"`
}

// GetManyRecordDraftsQuery lists the org's drafts. Status defaults to
// proposed — the review queue. EntitySlug narrows to drafts holding an item
// of that entity (entity_slugs). RecordId narrows to drafts whose items name
// that record (what a record page would show).
type GetManyRecordDraftsQuery struct {
	EntitySlug *string                      `json:"entity_slug" form:"entity_slug"`
	Status     *datamodel.RecordDraftStatus `json:"status" form:"status"`
	Intent     *datamodel.RecordDraftIntent `json:"intent" form:"intent"`
	RecordId   *string                      `json:"record_id" form:"record_id"`
	common.Pagination
	common.Sorting
}

type GetManyRecordDraftsResponse struct {
	Meta common.ResponseMeta     `json:"meta"`
	Data []datamodel.RecordDraft `json:"data"`
}
