package dialingapi

import (
	"time"

	"go.proteos.ai/model/common"
	dialingmodel "go.proteos.ai/model/dialing"
)

// CreateDialerSessionRequest starts a session on one queue
// (POST /dialer-sessions). Without AgentKey the operator is the caller, and
// the mode and auto dialing are copied from the queue. With it the operator
// is that voice agent and the session runs in agent mode: the service places
// its calls, acting as the caller.
type CreateDialerSessionRequest struct {
	DialerQueueId string `json:"dialer_queue_id" validate:"required,max=64"`
	// AgentKey is the voice agent that works the queue. Empty = the caller
	// works it themselves, from their softphone.
	AgentKey string `json:"agent_key,omitempty" validate:"omitempty,max=128"`
	// FromNumber is the caller id for the session's calls. Empty = the
	// connection's first number.
	FromNumber string `json:"from_number,omitempty" validate:"omitempty,max=32"`
}

type GetManyDialerSessionsQuery struct {
	DialerQueueId *string                           `json:"dialer_queue_id" form:"dialer_queue_id"`
	Status        *dialingmodel.DialerSessionStatus `json:"status" form:"status" validate:"omitempty,oneof=active paused ended"`
	// OperatorId narrows to the sessions of one operator.
	OperatorId *string `json:"operator_id" form:"operator_id"`
	common.Pagination
	common.Sorting
}

type GetManyDialerSessionsResponse struct {
	Meta common.ResponseMeta          `json:"meta"`
	Data []dialingmodel.DialerSession `json:"data"`
}

// DialerSessionState is a session with what it is working on right now: the
// item it holds, that item's dial attempts so far, and what the softphone
// should do next. Every session command returns it.
type DialerSessionState struct {
	DialerSession dialingmodel.DialerSession `json:"dialer_session"`
	// CurrentItem is the item the session holds. Nil between items and after
	// the queue ran empty. A parallel session holds one item per line: here
	// it is the item of the call the operator is on, nil while no line is
	// answered.
	CurrentItem *dialingmodel.DialerQueueItem `json:"current_item"`
	// CurrentItemCalls are the dial attempts of CurrentItem in this session,
	// oldest first.
	CurrentItemCalls []dialingmodel.Call `json:"current_item_calls"`
	// ActiveCall is the attempt that has not ended yet. Nil when no line is open.
	ActiveCall *dialingmodel.Call `json:"active_call"`
	// NextNumber is the number the next dial of CurrentItem places. Nil when
	// the item has no number left to try.
	NextNumber *DialerNumber `json:"next_number"`
	// AutoDialAt is when the softphone should send the next dial by itself.
	// Nil = wait for the operator.
	AutoDialAt *time.Time `json:"auto_dial_at"`
	// NextItem is the item the session would be handed after the one it
	// holds. A look, not a claim: on a shared queue another session may take
	// it first. Nil when nothing is due or the queue is not active.
	NextItem *DialerNextItem `json:"next_item"`
	// DueItemCount is how many items of the queue a session could take now.
	// The held item is not among them; NextItem is.
	DueItemCount int `json:"due_item_count"`
	// Counts are computed from the session's calls.
	Counts DialerSessionCounts `json:"counts"`
	// Lines are the calls of a parallel session that have not ended: the
	// numbers that ring right now and, once someone answered, the call the
	// operator is on (ActiveCall). Empty for every other mode.
	Lines []dialingmodel.Call `json:"lines"`
	// IsRepLegUp says that the softphone of a parallel session's operator is
	// in the session's conference. The session dials only while it is.
	IsRepLegUp bool `json:"is_rep_leg_up"`
	// IsAwaitingNext says that the operator of a parallel session spoke to a
	// person and has not pressed next since. The session dials no further
	// until they do.
	IsAwaitingNext bool `json:"is_awaiting_next"`
}

// DialerRepLeg is how the softphone of a parallel session's operator joins
// the session: it connects with ConferenceName and stays connected. Answered
// lines join the same conference. Only the operator is told the name.
type DialerRepLeg struct {
	ConferenceName string `json:"conference_name"`
}

// DialerNextItem names who a session calls next.
type DialerNextItem struct {
	DialerQueueItemId string `json:"dialer_queue_item_id"`
	// ContactName is the item's first contact with a number on file. Empty
	// when none has one or the directory did not answer.
	ContactName string `json:"contact_name"`
}

// DialerNumber is one dialable number of a contact.
type DialerNumber struct {
	ContactId        string `json:"contact_id"`
	ContactName      string `json:"contact_name"`
	ContactAddressId string `json:"contact_address_id"`
	Number           string `json:"number"`
	// HasOptedIn: the number, or its contact as a whole, has a recorded
	// opt-in. On a queue that requires one (DialerQueue.IsAgentOptInRequired)
	// a voice agent calls no other number.
	HasOptedIn bool `json:"has_opted_in"`
}

// DialerSessionCounts is what a session did so far.
type DialerSessionCounts struct {
	CallsPlaced int `json:"calls_placed"`
	// CallsConnected: a person or a machine picked up and the call reached
	// the operator. An abandoned call of a parallel session is not among them.
	CallsConnected int `json:"calls_connected"`
	ItemsCompleted int `json:"items_completed"`
	// ItemsRequeued: the contacts the session called that are back in the
	// queue: nobody was reached and they wait for another try, or their line
	// was hung up when somebody else answered.
	ItemsRequeued int `json:"items_requeued"`
	TalkSeconds   int `json:"talk_seconds"`
}
