package dialingmodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// DialerQueueItem is one person or company to reach, on one queue: one
// planned touch. It carries the state a contact, a brief or a call cannot —
// its priority, when it is due, and who holds it right now. How it ended is
// not stored here: its calls carry what the phone system saw, and a connected
// call's conversation carries the outcome.
type DialerQueueItem struct {
	Id            string `json:"id"`
	OrgId         string `json:"org_id"`
	DialerQueueId string `json:"dialer_queue_id"`
	// ContactIds are the people to reach, in the order to try them.
	ContactIds []string `json:"contact_ids"`
	// EntitySlug + RecordId name the platform record the item is about.
	EntitySlug string `json:"entity_slug"`
	RecordId   string `json:"record_id"`
	// ConversationBriefId is shown before and during the call and attached to
	// the conversation when the call connects.
	ConversationBriefId string `json:"conversation_brief_id"`
	// Goal is why the call is made, in a sentence or two.
	Goal string `json:"goal"`
	// Priority: higher is dialled first.
	Priority int `json:"priority" sortable:""`
	// DueAt: not dialled before this time. Nil = now.
	DueAt  *time.Time            `json:"due_at" sortable:""`
	Status DialerQueueItemStatus `json:"status" sortable:""`
	// ClaimedByDialerSessionId is the session that holds the item now.
	ClaimedByDialerSessionId string `json:"claimed_by_dialer_session_id"`
	// ClaimExpiresAt is the lease on the claim: past it the item is pending again.
	ClaimExpiresAt *time.Time `json:"claim_expires_at"`
	CompletedAt    *time.Time `json:"completed_at"`
	// DedupeKey is unique per queue: creating with a known key returns the
	// existing item.
	DedupeKey string         `json:"dedupe_key"`
	CreatedAt time.Time      `json:"created_at" sortable:""`
	CreatedBy common.UserRef `json:"created_by"`
	UpdatedAt time.Time      `json:"updated_at" sortable:""`
	UpdatedBy common.UserRef `json:"updated_by"`
}
