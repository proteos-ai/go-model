package dialingmodel

import (
	"time"

	"go.proteos.ai/model/common"
	conversationmodel "go.proteos.ai/model/conversation"
)

// DialerQueue is ordered outbound work with its calling rules. Everyone who
// works the queue follows the same rules; sequences, agents and imports fill
// it with items.
type DialerQueue struct {
	Id     string            `json:"id"`
	OrgId  string            `json:"org_id"`
	Name   string            `json:"name" sortable:""`
	Status DialerQueueStatus `json:"status" sortable:""`
	// Owner is the person or team that works the queue. Members of a team
	// share its items.
	Owner common.PrincipalRef `json:"owner"`
	// ConnectionId is the phone connection the queue dials from.
	ConnectionId string `json:"connection_id"`
	// ConversationTypeKey is the type a connected call's conversation gets
	// when the item's brief sets none. Empty = untyped.
	ConversationTypeKey string `json:"conversation_type_key"`
	// Purpose is what the person must not have opted out of (e.g. sales);
	// passed to the eligibility check on every claim.
	Purpose  string              `json:"purpose"`
	Ordering DialerQueueOrdering `json:"ordering"`
	// Mode is how the queue is dialled. A session copies it at start.
	Mode DialerMode `json:"mode"`
	// IsAutoDialingEnabled: sequential sessions dial the next call by
	// themselves. A session copies it at start.
	IsAutoDialingEnabled bool `json:"is_auto_dialing_enabled"`
	// IsAgentOptInRequired: a voice agent working this queue calls only
	// numbers with a recorded opt-in. Off unless the queue's editor turns it
	// on: whether an agent call needs prior consent depends on the country,
	// on who is called and on what the call is for, which the queue's owner
	// knows and the platform does not. Read on every claim, so a change holds
	// for running sessions too. People's sessions are never affected.
	IsAgentOptInRequired bool `json:"is_agent_opt_in_required"`
	// RingTimeoutSeconds is how long a call rings before it counts as no
	// answer. Never below MinRingTimeoutSeconds.
	RingTimeoutSeconds int `json:"ring_timeout_seconds"`
	// AutoDialDelaySeconds is the countdown before the next call in a
	// sequential session with auto dialing on. 0 dials at once.
	AutoDialDelaySeconds int `json:"auto_dial_delay_seconds"`
	// MaxAttemptsPerDay is the most calls to one contact per day from this
	// queue. It is also the most calls one item gets: past it the item is
	// done, reached or not.
	MaxAttemptsPerDay int `json:"max_attempts_per_day"`
	// RetryDelayMinutes is how long an item waits after its numbers were
	// tried without reaching anyone before it is due again. Read when the
	// item is put back, so a change holds for running sessions too.
	RetryDelayMinutes int `json:"retry_delay_minutes"`
	// MaxParallelDials is the most numbers dialled at once for one operator.
	// 1 keeps parallel dialing off.
	MaxParallelDials int `json:"max_parallel_dials"`
	// FallbackAgentKey names the phone agent that takes a call of a parallel
	// session when a person answers and neither the operator the line rang
	// for nor a teammate is free. "" = none: such a call is hung up and
	// stored as abandoned. Read on every answer, so a change holds at once.
	FallbackAgentKey string `json:"fallback_agent_key"`
	// AgentKey names the phone agent that works the queue by itself. While it
	// is set and the queue is active, the service keeps one standing agent
	// session open on the queue (DialerSession.IsStanding), which calls every
	// item when it is due, retries included, with no session for anybody to
	// start. Pausing the queue stops it placing calls; clearing the key or
	// archiving the queue ends it. "" = nobody: people and the sessions they
	// start work the queue.
	AgentKey string `json:"agent_key"`
	// AgentActingUserId is the agent's phone_config.acting_user_id, read from
	// the agent when AgentKey was last saved: the standing session works the
	// queue with that person's permissions, as the agent's tools do on its
	// calls. Saving AgentKey again reads it afresh. Set by the service only.
	AgentActingUserId string `json:"agent_acting_user_id"`
	// VoicemailAction is what an agent calling for the queue does on an
	// answering machine. "" = what the agent's own phone settings say.
	VoicemailAction VoicemailAction `json:"voicemail_action"`
	// MachineDetection is who tells a person from an answering machine on the
	// lines of a parallel session. provider: a machine on the operator's line
	// is hung up, and the other lines are cancelled once the provider says a
	// person answered. model: the same, with a hosted voice model in the
	// provider's place; it hangs up a voicemail only. off: nothing is hung up
	// by detection, and the other lines are cancelled HumanConfirmGrace after
	// the answer. Read on every line placed, so a change holds for running
	// sessions too.
	MachineDetection conversationmodel.MachineDetection `json:"machine_detection"`
	// IsDetectFirstEnabled has an answered line of a parallel session wait
	// for the voice model before it is put through: a person is put through,
	// a voicemail is hung up unheard, and a line the model cannot tell is put
	// through when its time is up. The person hears silence meanwhile. It
	// needs MachineDetection model, and a phone connection the dialer runs.
	// Off: a line is put through at the answer and the model listens beside
	// the call. Read on every answer, so a change holds for running sessions.
	IsDetectFirstEnabled bool `json:"is_detect_first_enabled"`
	// NumberOrder is which of a contact's numbers to try first, by line type.
	NumberOrder []LineType     `json:"number_order"`
	CreatedAt   time.Time      `json:"created_at" sortable:""`
	CreatedBy   common.UserRef `json:"created_by"`
	UpdatedAt   time.Time      `json:"updated_at" sortable:""`
	UpdatedBy   common.UserRef `json:"updated_by"`
}

// The defaults of a new queue and the bounds of its calling rules.
const (
	DefaultRingTimeoutSeconds   = 20
	MinRingTimeoutSeconds       = 15
	MaxRingTimeoutSeconds       = 120
	DefaultAutoDialDelaySeconds = 10
	MaxAutoDialDelaySeconds     = 600
	DefaultMaxAttemptsPerDay    = 5
	DefaultRetryDelayMinutes    = 60
	MinRetryDelayMinutes        = 1
	MaxRetryDelayMinutes        = 1440
	DefaultMaxParallelDials     = 1
	MaxMaxParallelDials         = 10
)
