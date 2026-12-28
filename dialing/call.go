package dialingmodel

import (
	"time"

	"go.proteos.ai/model/common"
	conversationmodel "go.proteos.ai/model/conversation"
)

// Call is one dial attempt to one number. Every attempt gets a row, including
// the ones nobody answers. It stores only what the phone system knows; the
// human result is the conversation's outcome.
type Call struct {
	Id        string        `json:"id"`
	OrgId     string        `json:"org_id"`
	Direction CallDirection `json:"direction"`
	// ConnectionId is the phone connection the call runs on.
	ConnectionId string `json:"connection_id"`
	// DialerQueueId, DialerQueueItemId and DialerSessionId are empty for a
	// call no queue placed.
	DialerQueueId     string `json:"dialer_queue_id"`
	DialerQueueItemId string `json:"dialer_queue_item_id"`
	DialerSessionId   string `json:"dialer_session_id"`
	// BridgedTo is the operator who took the call. Nil when nobody did. In a
	// parallel session a teammate may take a line that was answered while
	// the operator it rang for was talking: the call then moves to the
	// teammate's session, and CreatedBy keeps whose session dialled it.
	BridgedTo *common.UserRef `json:"bridged_to"`
	// ContactId is the person this attempt is for; ContactAddressId the
	// number dialled as an address of that contact.
	ContactId        string `json:"contact_id"`
	ContactAddressId string `json:"contact_address_id"`
	FromNumber       string `json:"from_number"`
	ToNumber         string `json:"to_number"`
	// Status is the telephony lifecycle, the same values a phone conversation
	// carries in its metadata.
	Status conversationmodel.CallStatus `json:"status" sortable:""`
	// WasAnsweredByMachine is what answer detection said. Nil = it did not
	// run or could not tell.
	WasAnsweredByMachine *bool `json:"was_answered_by_machine"`
	// MachineDetectionMs is how many milliseconds after the answer detection
	// reported. Nil = it never reported (the queue has it off, the call was
	// not answered, or it was placed from a softphone). Set with
	// WasAnsweredByMachine nil = it listened and could not tell.
	MachineDetectionMs *int `json:"machine_detection_ms"`
	// WasAbandoned: a person answered and no operator took the call in time.
	WasAbandoned bool       `json:"was_abandoned"`
	StartedAt    time.Time  `json:"started_at" sortable:""`
	AnsweredAt   *time.Time `json:"answered_at"`
	BridgedAt    *time.Time `json:"bridged_at"`
	EndedAt      *time.Time `json:"ended_at"`
	// ExternalCallId is the provider's id of the call.
	ExternalCallId string `json:"external_call_id"`
	// ConversationId is empty until the call has a conversation.
	ConversationId string         `json:"conversation_id"`
	CreatedAt      time.Time      `json:"created_at" sortable:""`
	CreatedBy      common.UserRef `json:"created_by"`
	UpdatedAt      time.Time      `json:"updated_at" sortable:""`
	UpdatedBy      common.UserRef `json:"updated_by"`
}
