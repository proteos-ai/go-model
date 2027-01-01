package dialingmodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// DialerSession is one operator's sitting on one queue in one mode, from
// start to stop. Counters (calls placed, connects, talk time) are computed
// from its calls; its heartbeat lives in Redis.
type DialerSession struct {
	Id    string `json:"id"`
	OrgId string `json:"org_id"`
	// Operator is who dials: a person or a voice agent.
	Operator      common.UserRef `json:"operator"`
	DialerQueueId string         `json:"dialer_queue_id"`
	// Mode and IsAutoDialingEnabled are copied from the queue when the
	// session starts and stay as they are.
	Mode                 DialerMode `json:"mode"`
	IsAutoDialingEnabled bool       `json:"is_auto_dialing_enabled"`
	// FromNumber is the caller id of the session's calls. Empty = the
	// connection's first number.
	FromNumber string `json:"from_number"`
	// IsStanding says that the queue keeps the session open for its
	// AgentKey: it waits when nothing is due instead of ending, and only
	// clearing the queue's agent or archiving the queue ends it.
	IsStanding bool                   `json:"is_standing"`
	Status     DialerSessionStatus    `json:"status" sortable:""`
	StartedAt  time.Time              `json:"started_at" sortable:""`
	EndedAt    *time.Time             `json:"ended_at"`
	EndReason  DialerSessionEndReason `json:"end_reason"`
	CreatedAt  time.Time              `json:"created_at" sortable:""`
	CreatedBy  common.UserRef         `json:"created_by"`
	UpdatedAt  time.Time              `json:"updated_at" sortable:""`
	UpdatedBy  common.UserRef         `json:"updated_by"`
}
