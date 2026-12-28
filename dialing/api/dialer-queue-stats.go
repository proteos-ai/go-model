package dialingapi

import (
	"time"

	"go.proteos.ai/model/common"
)

// MaxDialerQueueStatsPeriodDays bounds the period one stats read may cover.
const MaxDialerQueueStatsPeriodDays = 92

// GetDialerQueueStatsQuery picks the period of GET /dialer-queues/:id/stats.
// To defaults to now, From to 24 hours before To.
type GetDialerQueueStatsQuery struct {
	From *time.Time `json:"from" form:"from"`
	To   *time.Time `json:"to" form:"to"`
}

// DialerQueueStats is a queue in numbers: what is on it right now, and what
// was done on it in a period.
type DialerQueueStats struct {
	DialerQueueId string                `json:"dialer_queue_id"`
	Items         DialerQueueItemCounts `json:"items"`
	Period        DialerQueuePeriod     `json:"period"`
}

// DialerQueueItemCounts counts the queue's items as they stand now.
type DialerQueueItemCounts struct {
	// Pending items wait for a session. An item whose claim ran out counts
	// as pending, the way the next claim treats it.
	Pending int `json:"pending"`
	// Due is the part of Pending a session could take now: no due time, or
	// one that has passed.
	Due int `json:"due"`
	// NextDueAt is the earliest due time among the pending items that are
	// not due yet. Nil when there is none.
	NextDueAt *time.Time `json:"next_due_at"`
	// Claimed items are held by a session right now.
	Claimed   int `json:"claimed"`
	Completed int `json:"completed"`
	Canceled  int `json:"canceled"`
}

// DialerQueuePeriod is what happened on the queue from From (inclusive) to To
// (exclusive). Calls and Operators cover the calls the caller may read: a
// caller with the calls permission for their own rows gets their own calls.
type DialerQueuePeriod struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	// ItemsCompleted counts the items completed in the period.
	ItemsCompleted int        `json:"items_completed"`
	Calls          CallCounts `json:"calls"`
	// Operators splits Calls by who dialled, most calls first.
	Operators []OperatorCallCounts `json:"operators"`
}

// CallCounts sums dial attempts. A rate is 0 when it has nothing to divide by.
type CallCounts struct {
	CallsPlaced int `json:"calls_placed"`
	// CallsConnected: a person or a machine picked up and the call reached
	// the operator. An abandoned call is not among them.
	CallsConnected int `json:"calls_connected"`
	// CallsAbandoned: a person answered and no operator took the call in time.
	CallsAbandoned int `json:"calls_abandoned"`
	// ContactsCalled counts the distinct contacts the calls went to.
	ContactsCalled int `json:"contacts_called"`
	TalkSeconds    int `json:"talk_seconds"`
	// ConnectRate is CallsConnected / CallsPlaced.
	ConnectRate float64 `json:"connect_rate"`
	// AbandonRate is CallsAbandoned / the calls a person answered: the figure
	// the 3% rule for abandoned calls is measured on.
	AbandonRate float64 `json:"abandon_rate"`
	// AttemptsPerContact is CallsPlaced / ContactsCalled.
	AttemptsPerContact float64 `json:"attempts_per_contact"`
	// MachineVerdicts is what machine detection reported about these calls.
	MachineVerdicts MachineVerdictCounts `json:"machine_verdicts"`
}

// MachineVerdictCounts sums what machine detection reported about answered
// calls. A call detection never reported on is in none of the counts: its
// queue has detection off, or it was placed from a softphone.
type MachineVerdictCounts struct {
	// Person and Machine count the calls detection took for one or the other.
	Person  int `json:"person"`
	Machine int `json:"machine"`
	// Undecided counts the calls detection listened to and could not tell.
	Undecided int `json:"undecided"`
	// MedianMs is the median time from the answer to the report, in
	// milliseconds, over all three. Null when detection reported on no call.
	MedianMs *int `json:"median_ms"`
}

// OperatorCallCounts is one operator's share of a period's calls.
type OperatorCallCounts struct {
	Operator common.UserRef `json:"operator"`
	CallCounts
}
