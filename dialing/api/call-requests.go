package dialingapi

import (
	"time"

	"go.proteos.ai/model/common"
	conversationmodel "go.proteos.ai/model/conversation"
	dialingmodel "go.proteos.ai/model/dialing"
)

// ReportCallRequest is what the softphone tells dialer-service about a call
// it placed for a session (PATCH /calls/:id): the provider's id once known,
// the status as it moves forward, and the conversation the call became.
// Until call control moves into dialer-service, this is how a call row learns
// what happened on the line.
type ReportCallRequest struct {
	Status         *conversationmodel.CallStatus `json:"status,omitempty" validate:"omitempty,oneof=ringing in_progress completed no_answer busy failed canceled"`
	ExternalCallId *string                       `json:"external_call_id,omitempty" validate:"omitempty,max=128"`
	ConversationId *string                       `json:"conversation_id,omitempty" validate:"omitempty,max=64"`
}

type GetManyCallsQuery struct {
	DialerQueueId     *string                       `json:"dialer_queue_id" form:"dialer_queue_id"`
	DialerQueueItemId *string                       `json:"dialer_queue_item_id" form:"dialer_queue_item_id"`
	DialerSessionId   *string                       `json:"dialer_session_id" form:"dialer_session_id"`
	ContactId         *string                       `json:"contact_id" form:"contact_id"`
	Status            *conversationmodel.CallStatus `json:"status" form:"status" validate:"omitempty,oneof=queued ringing in_progress completed no_answer busy failed canceled"`
	WasAbandoned      *bool                         `json:"was_abandoned" form:"was_abandoned"`
	StartedAfter      *time.Time                    `json:"started_after" form:"started_after"`
	StartedBefore     *time.Time                    `json:"started_before" form:"started_before"`
	common.Pagination
	common.Sorting
}

type GetManyCallsResponse struct {
	Meta common.ResponseMeta `json:"meta"`
	Data []dialingmodel.Call `json:"data"`
}
