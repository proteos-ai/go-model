package dialingapi

import (
	"time"

	"go.proteos.ai/model/common"
	dialingmodel "go.proteos.ai/model/dialing"
)

// MaxDialerQueueItemsPerRequest bounds one batch create.
const MaxDialerQueueItemsPerRequest = 200

// CreateDialerQueueItemRequest adds one item to a queue
// (POST /dialer-queues/:id/items). With a DedupeKey the queue already knows,
// the existing item is returned instead of a second one.
type CreateDialerQueueItemRequest struct {
	ContactIds          []string   `json:"contact_ids" validate:"required,min=1,max=20,dive,required,max=64"`
	EntitySlug          string     `json:"entity_slug,omitempty" validate:"omitempty,max=128"`
	RecordId            string     `json:"record_id,omitempty" validate:"omitempty,max=64"`
	ConversationBriefId string     `json:"conversation_brief_id,omitempty" validate:"omitempty,max=64"`
	Goal                string     `json:"goal,omitempty" validate:"omitempty,max=2000"`
	Priority            int        `json:"priority,omitempty"`
	DueAt               *time.Time `json:"due_at,omitempty"`
	DedupeKey           string     `json:"dedupe_key,omitempty" validate:"omitempty,max=255"`
}

// CreateDialerQueueItemsRequest adds several items in one call
// (POST /dialer-queues/:id/items/batch).
type CreateDialerQueueItemsRequest struct {
	Items []CreateDialerQueueItemRequest `json:"items" validate:"required,min=1,max=200,dive"`
}

// UpdateDialerQueueItemRequest changes a pending item; nil leaves a field as is.
type UpdateDialerQueueItemRequest struct {
	ConversationBriefId *string                    `json:"conversation_brief_id,omitempty" validate:"omitempty,max=64"`
	Goal                *string                    `json:"goal,omitempty" validate:"omitempty,max=2000"`
	Priority            *int                       `json:"priority,omitempty"`
	DueAt               common.Optional[time.Time] `json:"due_at"`
}

type GetManyDialerQueueItemsQuery struct {
	DialerQueueId *string                             `json:"dialer_queue_id" form:"dialer_queue_id"`
	Status        *dialingmodel.DialerQueueItemStatus `json:"status" form:"status" validate:"omitempty,oneof=pending claimed completed canceled"`
	ContactId     *string                             `json:"contact_id" form:"contact_id"`
	EntitySlug    *string                             `json:"entity_slug" form:"entity_slug"`
	RecordId      *string                             `json:"record_id" form:"record_id"`
	common.Pagination
	common.Sorting
}

type GetManyDialerQueueItemsResponse struct {
	Meta common.ResponseMeta            `json:"meta"`
	Data []dialingmodel.DialerQueueItem `json:"data"`
}

type CreateDialerQueueItemsResponse struct {
	Data []dialingmodel.DialerQueueItem `json:"data"`
}
