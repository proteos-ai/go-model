// Package dialingmodel is the shared model of dialer-service: dialer queues
// (ordered outbound work with its calling rules), dialer queue items (who to
// reach), dialer sessions (one operator's sitting on one queue) and calls (one
// row per dial attempt). The human result of a call is never stored here: it
// is the conversation's outcome_key in conversation-service.
package dialingmodel

// DialerQueueStatus is a queue's lifecycle. A paused queue hands out no
// items; an archived one is retired, its items and calls stay readable.
type DialerQueueStatus string

const (
	DialerQueueStatusActive   DialerQueueStatus = "active"
	DialerQueueStatusPaused   DialerQueueStatus = "paused"
	DialerQueueStatusArchived DialerQueueStatus = "archived"
)

// DialerQueueOrdering is the order a queue hands out its due items.
type DialerQueueOrdering string

const (
	// DialerQueueOrderingPriority: highest priority first, then earliest due_at.
	DialerQueueOrderingPriority DialerQueueOrdering = "priority"
	// DialerQueueOrderingCreatedAt: first in, first out.
	DialerQueueOrderingCreatedAt DialerQueueOrdering = "created_at"
)

// DialerMode decides how many calls the pacing rule places for one operator.
// A queue names sequential, parallel or adaptive; a session copies its
// queue's mode at start, or runs in agent mode when its operator is a voice
// agent.
type DialerMode string

const (
	// DialerModeSequential is one call at a time. With auto dialing off it is
	// what other dialers call preview dialing.
	DialerModeSequential DialerMode = "sequential"
	// DialerModeAgent is a voice agent calling each item itself.
	DialerModeAgent DialerMode = "agent"
	// DialerModeParallel dials max_parallel_dials numbers at once.
	DialerModeParallel DialerMode = "parallel"
	// DialerModeAdaptive is parallel where the dialer picks the number of
	// calls, between 1 and max_parallel_dials.
	DialerModeAdaptive DialerMode = "adaptive"
)

// LineType orders a contact's numbers in a queue's number_order.
type LineType string

const (
	LineTypeMobile LineType = "mobile"
	LineTypeDirect LineType = "direct"
	LineTypeMain   LineType = "main"
)

// DialerQueueItemStatus is an item's lifecycle. completed: one of its calls
// connected, or its numbers were tried without reaching anyone. canceled: it
// was withdrawn; the row and its calls stay.
type DialerQueueItemStatus string

const (
	DialerQueueItemStatusPending   DialerQueueItemStatus = "pending"
	DialerQueueItemStatusClaimed   DialerQueueItemStatus = "claimed"
	DialerQueueItemStatusCompleted DialerQueueItemStatus = "completed"
	DialerQueueItemStatusCanceled  DialerQueueItemStatus = "canceled"
)

// IsTerminal reports whether the item can no longer be dialled.
func (status DialerQueueItemStatus) IsTerminal() bool {
	return status == DialerQueueItemStatusCompleted || status == DialerQueueItemStatusCanceled
}

// DialerSessionStatus is a session's lifecycle.
type DialerSessionStatus string

const (
	DialerSessionStatusActive DialerSessionStatus = "active"
	DialerSessionStatusPaused DialerSessionStatus = "paused"
	DialerSessionStatusEnded  DialerSessionStatus = "ended"
)

// DialerSessionEndReason says why a session ended.
type DialerSessionEndReason string

const (
	// DialerSessionEndReasonStopped: someone ended it.
	DialerSessionEndReasonStopped DialerSessionEndReason = "stopped"
	// DialerSessionEndReasonQueueEmpty: the queue had no item left to hand out.
	DialerSessionEndReasonQueueEmpty DialerSessionEndReason = "queue_empty"
	// DialerSessionEndReasonTimedOut: its heartbeat was lost.
	DialerSessionEndReasonTimedOut DialerSessionEndReason = "timed_out"
)

// CallDirection is who started the call.
type CallDirection string

const (
	CallDirectionOutbound CallDirection = "outbound"
	CallDirectionInbound  CallDirection = "inbound"
)
