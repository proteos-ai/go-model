package datamodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// RecordDraftIntent is WHAT a draft proposes to do to the entity's records.
// Record-only (the entity rides the draft), hence the short verbs — the
// page-button intent vocabulary (`create_record`, …) spans actions and
// workflows too and is mapped at the UI boundary.
type RecordDraftIntent string

const (
	RecordDraftIntentCreate RecordDraftIntent = "create"
	RecordDraftIntentUpdate RecordDraftIntent = "update"
	RecordDraftIntentDelete RecordDraftIntent = "delete"
	RecordDraftIntentUpsert RecordDraftIntent = "upsert"
)

// IsValid reports whether the intent is a known value.
func (intent RecordDraftIntent) IsValid() bool {
	switch intent {
	case RecordDraftIntentCreate, RecordDraftIntentUpdate, RecordDraftIntentDelete, RecordDraftIntentUpsert:
		return true
	}
	return false
}

// RecordDraftStatus is the review lifecycle of a draft: proposed (awaiting a
// verdict), approved (applied exactly as proposed), approved_with_changes
// (the reviewer edited the proposal, then it was applied — Changes says what
// they altered), rejected (never applied). The last three are terminal.
//
// The status is DERIVED by the server from the per-item verdicts and Changes
// — a resolver never names the outcome, they only say what to apply or
// decline. A draft stays proposed until every item has a verdict; then all
// accepted ⇒ approved, all rejected ⇒ rejected, anything else ⇒
// approved_with_changes.
type RecordDraftStatus string

const (
	RecordDraftStatusProposed            RecordDraftStatus = "proposed"
	RecordDraftStatusApproved            RecordDraftStatus = "approved"
	RecordDraftStatusApprovedWithChanges RecordDraftStatus = "approved_with_changes"
	RecordDraftStatusRejected            RecordDraftStatus = "rejected"
)

// IsValid reports whether the status is a known value.
func (status RecordDraftStatus) IsValid() bool {
	switch status {
	case RecordDraftStatusProposed, RecordDraftStatusApproved, RecordDraftStatusApprovedWithChanges, RecordDraftStatusRejected:
		return true
	}
	return false
}

// IsTerminal reports whether the draft can still be approved or rejected.
func (status RecordDraftStatus) IsTerminal() bool {
	return status.IsValid() && status != RecordDraftStatusProposed
}

// RecordDraftSourceType is what kind of process proposed a draft, so lists
// can show only the suggestions of some of them (only research runs, say).
// It is set by the proposer and is empty when not known — a draft from the
// UI or a plain API caller. The free-form Source carries the ids.
type RecordDraftSourceType string

const (
	RecordDraftSourceTypeResearchRun   RecordDraftSourceType = "research_run"
	RecordDraftSourceTypeEnrichmentRun RecordDraftSourceType = "enrichment_run"
	RecordDraftSourceTypeSignal        RecordDraftSourceType = "signal"
	RecordDraftSourceTypeAgent         RecordDraftSourceType = "agent"
)

// RecordDraftSourceTypes is the accepted set, in display order.
var RecordDraftSourceTypes = []RecordDraftSourceType{
	RecordDraftSourceTypeResearchRun,
	RecordDraftSourceTypeEnrichmentRun,
	RecordDraftSourceTypeSignal,
	RecordDraftSourceTypeAgent,
}

// RecordDraftSourceTypeNotSet is a FILTER value only, never stored: it
// matches drafts without a source type.
const RecordDraftSourceTypeNotSet RecordDraftSourceType = "not_set"

// IsValid reports whether the source type is a known value (empty is not).
func (sourceType RecordDraftSourceType) IsValid() bool {
	switch sourceType {
	case RecordDraftSourceTypeResearchRun, RecordDraftSourceTypeEnrichmentRun, RecordDraftSourceTypeSignal,
		RecordDraftSourceTypeAgent:
		return true
	}
	return false
}

// IsValidFilter reports whether the value may appear in a source type
// filter: a known type, or not_set.
func (sourceType RecordDraftSourceType) IsValidFilter() bool {
	return sourceType.IsValid() || sourceType == RecordDraftSourceTypeNotSet
}

func (RecordDraftSourceType) Enum() []interface{} {
	out := make([]interface{}, len(RecordDraftSourceTypes))
	for i, sourceType := range RecordDraftSourceTypes {
		out[i] = sourceType
	}
	return out
}

// RecordDraftItem is ONE proposed write, keyed like a batch transaction
// (transaction_id is the batch endpoints' name for "this item's key").
//
// Shape per intent — create: Data, no Id · update: Id + Data · delete: Id, no
// Data · upsert: Data, Id optional (present ⇒ update, absent ⇒ create, the
// RecordService.Upsert routing). `id` never rides inside Data.
//
// EntitySlug is the entity this item writes; empty means the draft's own
// entity_slug, so a single-entity draft never has to repeat it. A draft can
// hold items of several entities.
//
// A relation attribute in Data can point at ANOTHER ITEM of the same draft
// instead of a record id: `{"transaction_id": "1"}` (RecordDraftReference).
// The reference is resolved to that item's record id when the draft is
// applied, parents first.
//
// Evidence says where a proposed value came from, per attribute of Data.
type RecordDraftItem struct {
	TransactionId string                         `json:"transaction_id"`
	EntitySlug    string                         `json:"entity_slug,omitempty"`
	Id            string                         `json:"id,omitempty"`
	Data          map[string]any                 `json:"data,omitempty"`
	Evidence      map[string]RecordDraftEvidence `json:"evidence,omitempty"`
}

// RecordDraftReferenceKey is the single key of a reference to another item
// of the same draft: a relation value of the form {"transaction_id": "1"}.
const RecordDraftReferenceKey = "transaction_id"

// RecordDraftCitation is one source behind a proposed value.
type RecordDraftCitation struct {
	Title   string `json:"title,omitempty"`
	Url     string `json:"url,omitempty"`
	Snippet string `json:"snippet,omitempty"`
}

// RecordDraftEvidence is why the proposer believes ONE proposed value: a
// short label ("LeadMagic", "Annual report 2025"), how sure it is (0..1) and
// the sources. All optional; shown to the reviewer next to the value.
type RecordDraftEvidence struct {
	Label      string                `json:"label,omitempty"`
	Confidence *float64              `json:"confidence,omitempty"`
	Citations  []RecordDraftCitation `json:"citations,omitempty"`
}

// RecordDraftVerdict is a reviewer's decision on one item, or on one
// attribute of an item: accepted (written as proposed), edited (written, but
// not exactly as proposed — values changed or attributes left out; items
// only) or rejected (never written).
type RecordDraftVerdict string

const (
	RecordDraftVerdictAccepted RecordDraftVerdict = "accepted"
	RecordDraftVerdictEdited   RecordDraftVerdict = "edited"
	RecordDraftVerdictRejected RecordDraftVerdict = "rejected"
)

// RecordDraftItemVerdict is what has been decided about ONE item so far.
// Verdict is set once the whole item is decided; while only some of its
// attributes are, it is empty and Attributes names them (accepted or
// rejected each). Attributes stays on a decided item whose attributes were
// decided one by one, as the record of which were written.
type RecordDraftItemVerdict struct {
	TransactionId string                        `json:"transaction_id"`
	Verdict       RecordDraftVerdict            `json:"verdict,omitempty"`
	Attributes    map[string]RecordDraftVerdict `json:"attributes,omitempty"`
}

// RecordDraftProposedValue is ONE value a proposed draft would write, next to
// what the record holds now — the flat read model behind the suggestions
// overlay on record tables. RecordId is empty for a value of a record the
// draft would create. Only undecided values of proposed drafts appear, and
// never an attribute the reader may not read.
//
// RecordDraftUpdatedAt is the draft's updated_at when the value was read. An
// approve that accepts this value passes it as expected_updated_at, so a
// draft revised since is refused instead of writing a value nobody saw.
type RecordDraftProposedValue struct {
	RecordId             string               `json:"record_id,omitempty"`
	Attribute            string               `json:"attribute"`
	Current              any                  `json:"current"`
	Proposed             any                  `json:"proposed"`
	Evidence             *RecordDraftEvidence `json:"evidence,omitempty"`
	RecordDraftId        string               `json:"record_draft_id"`
	TransactionId        string               `json:"transaction_id"`
	CreatedAt            time.Time            `json:"created_at"`
	RecordDraftUpdatedAt time.Time            `json:"record_draft_updated_at"`
}

// RecordDraftItemResultStatus is one item's apply outcome.
type RecordDraftItemResultStatus string

const (
	RecordDraftItemResultStatusSuccess RecordDraftItemResultStatus = "success"
	RecordDraftItemResultStatusError   RecordDraftItemResultStatus = "error"
)

// RecordDraftItemError carries the SAME facts the single-record endpoint
// would have answered with (code, message, status, details) — a draft row's
// failure is as actionable as a standalone write's.
type RecordDraftItemError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Status  int            `json:"status,omitempty"`
	Details map[string]any `json:"details,omitempty"`
}

// RecordDraftItemResult is the outcome of applying one item — the batch
// result minus the record itself (the jsonb stays small; a client re-reads
// the record by id).
type RecordDraftItemResult struct {
	TransactionId string                      `json:"transaction_id"`
	Status        RecordDraftItemResultStatus `json:"status"`
	RecordId      string                      `json:"record_id,omitempty"`
	Error         *RecordDraftItemError       `json:"error,omitempty"`
}

// RecordDraftChangeKind names ONE thing the reviewer altered before applying.
type RecordDraftChangeKind string

const (
	// RecordDraftChangeItemDropped: a whole item (a row of a mass draft) was
	// left out — "do not do this one".
	RecordDraftChangeItemDropped RecordDraftChangeKind = "item_dropped"
	// RecordDraftChangeAttributeChanged: a proposed value was edited.
	RecordDraftChangeAttributeChanged RecordDraftChangeKind = "attribute_changed"
	// RecordDraftChangeAttributeRemoved: a proposed field was removed from the
	// item (the record keeps what it had).
	RecordDraftChangeAttributeRemoved RecordDraftChangeKind = "attribute_removed"
	// RecordDraftChangeAttributeAdded: the reviewer brought in a field the
	// proposer had not named.
	RecordDraftChangeAttributeAdded RecordDraftChangeKind = "attribute_added"
	// RecordDraftChangeItemAdded: the reviewer added a whole item (a row) the
	// proposer had not proposed. Applied carries its data; no Attribute.
	RecordDraftChangeItemAdded RecordDraftChangeKind = "item_added"
)

// RecordDraftVersionKind says how a version of a draft's items came to be.
// Who the actor was cannot tell it — an agent acts AS its user — so the
// caller names it: the proposer revising its proposal, or a reviewer editing.
type RecordDraftVersionKind string

const (
	// RecordDraftVersionKindProposed is version 1: what was proposed.
	RecordDraftVersionKindProposed RecordDraftVersionKind = "proposed"
	// RecordDraftVersionKindRevised is the proposer changing its proposal
	// (an agent's update_record_draft). It moves the baseline the reviewer's
	// changes are measured against.
	RecordDraftVersionKindRevised RecordDraftVersionKind = "revised"
	// RecordDraftVersionKindEdited is a reviewer's edit. Saves by the same
	// person update one version, so editing makes one version, not hundreds.
	RecordDraftVersionKindEdited RecordDraftVersionKind = "edited"
)

// IsValid reports whether the kind is a known value.
func (kind RecordDraftVersionKind) IsValid() bool {
	switch kind {
	case RecordDraftVersionKindProposed, RecordDraftVersionKindRevised, RecordDraftVersionKindEdited:
		return true
	}
	return false
}

// IsProposer reports whether the version speaks for the proposer — the
// baseline a reviewer's changes are diffed against.
func (kind RecordDraftVersionKind) IsProposer() bool {
	return kind == RecordDraftVersionKindProposed || kind == RecordDraftVersionKindRevised
}

// RecordDraftVersion is one step in a draft's history: the complete items
// (and summary) as they stood after that step.
type RecordDraftVersion struct {
	Id            string                 `json:"id"`
	OrgId         string                 `json:"org_id"`
	RecordDraftId string                 `json:"record_draft_id"`
	Version       int                    `json:"version"`
	Kind          RecordDraftVersionKind `json:"kind"`
	Summary       string                 `json:"summary"`
	Items         []RecordDraftItem      `json:"items"`
	CreatedAt     time.Time              `json:"created_at"`
	CreatedBy     common.UserRef         `json:"created_by"`
	UpdatedAt     time.Time              `json:"updated_at"`
	UpdatedBy     common.UserRef         `json:"updated_by"`
}

// RecordDraftChange is one entry of the reviewer's delta, diffed against the
// proposer's LATEST version — the proposal, or the proposer's last revision
// of it — never against an earlier attempt or a reviewer's own edit.
//
// Current is the record's value BEFORE the write — what the reviewer saw —
// captured for existing targets only (a create, an upsert without id and an
// item_dropped have none). HasCurrent says whether it was captured: a
// captured null is a real value ("the field was empty"), an uncaptured one
// is unknown. Current, Proposed and Applied are never omitted from the JSON.
//
// Current is STORED for the proposer's benefit (an agent learning from its
// reviews) but not yet exposed by the API: it is a record value, and a
// draft reader holding record-drafts:read may not be allowed to read the
// record or that attribute. Responses carry it redacted (HasCurrent false,
// Current null) until reads apply the record's own access rules.
type RecordDraftChange struct {
	TransactionId string                `json:"transaction_id"`
	Kind          RecordDraftChangeKind `json:"kind"`
	Attribute     string                `json:"attribute,omitempty"`
	HasCurrent    bool                  `json:"has_current"`
	Current       any                   `json:"current"`
	Proposed      any                   `json:"proposed"`
	Applied       any                   `json:"applied"`
}

// RecordDraft is a PROPOSED record write awaiting a human (or reviewing
// agent) verdict — the record sibling of a draft message. An agent, or any
// caller holding record-drafts:write, describes the write it would make; a
// resolver approves (applies as proposed), approves with changes (edits, then
// applies) or rejects. Approve executes through the normal record write path
// AS THE RESOLVER, so entity permissions, hooks, validation and events apply
// exactly as for a direct write.
//
// Items is the draft as it stands NOW: the proposal, as revised by the
// proposer and edited by reviewers while it is proposed (each save is a
// RecordDraftVersion; Version is the newest one's number). AppliedItems is
// what the last approve attempt sent (nil until one). Results is the latest
// outcome per transaction_id across attempts. Verdicts is what has been
// decided so far, per item (and per attribute, for a scoped approve or
// reject) — an approve only sends what is still undecided, so a re-approve
// after a partial failure never repeats a write. Changes is the reviewer's
// delta against the proposer's LATEST version (empty ⇔ approved, non-empty ⇔
// approved_with_changes).
//
// EntitySlug is the entity of every item that names none; EntitySlugs is
// every entity the items write, for listing.
// Source is the caller-supplied provenance (agent_key, session_id, …);
// SourceType is what kind of process proposed it (empty when not known);
// CreatedBy is always the acting user.
type RecordDraft struct {
	Id           string                   `json:"id" sortable:""`
	OrgId        string                   `json:"org_id"`
	EntitySlug   string                   `json:"entity_slug" sortable:""`
	EntitySlugs  []string                 `json:"entity_slugs"`
	Intent       RecordDraftIntent        `json:"intent" sortable:""`
	Status       RecordDraftStatus        `json:"status" sortable:""`
	Summary      string                   `json:"summary"`
	Items        []RecordDraftItem        `json:"items"`
	Version      int                      `json:"version"`
	AppliedItems []RecordDraftItem        `json:"applied_items,omitempty"`
	Results      []RecordDraftItemResult  `json:"results,omitempty"`
	Changes      []RecordDraftChange      `json:"changes,omitempty"`
	Verdicts     []RecordDraftItemVerdict `json:"verdicts,omitempty"`
	Source       map[string]any           `json:"source,omitempty"`
	SourceType   RecordDraftSourceType    `json:"source_type,omitempty"`
	Reason       *string                  `json:"reason,omitempty"`
	ResolvedBy   *common.UserRef          `json:"resolved_by,omitempty"`
	ResolvedAt   *time.Time               `json:"resolved_at,omitempty"`
	CreatedAt    time.Time                `json:"created_at" sortable:""`
	CreatedBy    common.UserRef           `json:"created_by"`
	UpdatedAt    time.Time                `json:"updated_at" sortable:""`
	UpdatedBy    common.UserRef           `json:"updated_by"`
	// ApplyingSince is set while an approve is writing the draft's records:
	// saves, rejects and other approves are refused (409
	// record_draft_applying) until it has stored its outcome.
	ApplyingSince *time.Time `json:"applying_since,omitempty"`
	// LastTransactionId is the highest numeric transaction_id the draft has
	// ever handed out, so an id dropped by a later edit is never reused.
	LastTransactionId int `json:"-"`
}
