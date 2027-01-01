package dialingapi

import (
	"go.proteos.ai/model/common"
	conversationmodel "go.proteos.ai/model/conversation"
	dialingmodel "go.proteos.ai/model/dialing"
)

// CreateDialerQueueRequest creates a queue (POST /dialer-queues). Owner
// defaults to the caller. Mode defaults to sequential, IsAutoDialingEnabled
// to true, IsAgentOptInRequired to false, and the calling rules to the
// model's defaults. FallbackAgentKey must name an agent that takes phone
// calls and that the caller may use. AgentKey must too, and the caller must
// be allowed to lend the agent's acting user: be that user, or hold write
// permission on all agents. MachineDetection defaults to provider.
type CreateDialerQueueRequest struct {
	Name                 string                             `json:"name" validate:"required,max=255"`
	Owner                *common.PrincipalRef               `json:"owner,omitempty"`
	ConnectionId         string                             `json:"connection_id" validate:"required,max=64"`
	ConversationTypeKey  string                             `json:"conversation_type_key,omitempty" validate:"omitempty,max=128"`
	Purpose              string                             `json:"purpose,omitempty" validate:"omitempty,max=64"`
	Ordering             dialingmodel.DialerQueueOrdering   `json:"ordering,omitempty" validate:"omitempty,oneof=priority created_at"`
	Mode                 dialingmodel.DialerMode            `json:"mode,omitempty" validate:"omitempty,oneof=sequential parallel adaptive"`
	IsAutoDialingEnabled *bool                              `json:"is_auto_dialing_enabled,omitempty"`
	IsAgentOptInRequired *bool                              `json:"is_agent_opt_in_required,omitempty"`
	RingTimeoutSeconds   *int                               `json:"ring_timeout_seconds,omitempty"`
	AutoDialDelaySeconds *int                               `json:"auto_dial_delay_seconds,omitempty"`
	MaxAttemptsPerDay    *int                               `json:"max_attempts_per_day,omitempty"`
	RetryDelayMinutes    *int                               `json:"retry_delay_minutes,omitempty"`
	MaxParallelDials     *int                               `json:"max_parallel_dials,omitempty"`
	FallbackAgentKey     string                             `json:"fallback_agent_key,omitempty" validate:"omitempty,max=128"`
	AgentKey             string                             `json:"agent_key,omitempty" validate:"omitempty,max=128"`
	VoicemailAction      dialingmodel.VoicemailAction       `json:"voicemail_action,omitempty" validate:"omitempty,oneof=leave_message hang_up"`
	MachineDetection     conversationmodel.MachineDetection `json:"machine_detection,omitempty" validate:"omitempty,oneof=off provider model"`
	IsDetectFirstEnabled *bool                              `json:"is_detect_first_enabled,omitempty"`
	NumberOrder          []dialingmodel.LineType            `json:"number_order,omitempty" validate:"omitempty,max=3,dive,oneof=mobile direct main"`
}

// UpdateDialerQueueRequest is a partial update; nil leaves a field as is.
// Status changes go through pause / resume / archive. Running sessions keep
// the mode and auto dialing they started with. FallbackAgentKey "" removes
// the fallback agent. AgentKey "" stops the queue's own agent; naming an
// agent, the same one included, reads its acting user afresh.
type UpdateDialerQueueRequest struct {
	Name                 *string                             `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Owner                *common.PrincipalRef                `json:"owner,omitempty"`
	ConnectionId         *string                             `json:"connection_id,omitempty" validate:"omitempty,min=1,max=64"`
	ConversationTypeKey  *string                             `json:"conversation_type_key,omitempty" validate:"omitempty,max=128"`
	Purpose              *string                             `json:"purpose,omitempty" validate:"omitempty,max=64"`
	Ordering             *dialingmodel.DialerQueueOrdering   `json:"ordering,omitempty" validate:"omitempty,oneof=priority created_at"`
	Mode                 *dialingmodel.DialerMode            `json:"mode,omitempty" validate:"omitempty,oneof=sequential parallel adaptive"`
	IsAutoDialingEnabled *bool                               `json:"is_auto_dialing_enabled,omitempty"`
	IsAgentOptInRequired *bool                               `json:"is_agent_opt_in_required,omitempty"`
	RingTimeoutSeconds   *int                                `json:"ring_timeout_seconds,omitempty"`
	AutoDialDelaySeconds *int                                `json:"auto_dial_delay_seconds,omitempty"`
	MaxAttemptsPerDay    *int                                `json:"max_attempts_per_day,omitempty"`
	RetryDelayMinutes    *int                                `json:"retry_delay_minutes,omitempty"`
	MaxParallelDials     *int                                `json:"max_parallel_dials,omitempty"`
	FallbackAgentKey     *string                             `json:"fallback_agent_key,omitempty" validate:"omitempty,max=128"`
	AgentKey             *string                             `json:"agent_key,omitempty" validate:"omitempty,max=128"`
	VoicemailAction      *dialingmodel.VoicemailAction       `json:"voicemail_action,omitempty" validate:"omitnil,oneof='' leave_message hang_up"`
	MachineDetection     *conversationmodel.MachineDetection `json:"machine_detection,omitempty" validate:"omitempty,oneof=off provider model"`
	IsDetectFirstEnabled *bool                               `json:"is_detect_first_enabled,omitempty"`
	NumberOrder          *[]dialingmodel.LineType            `json:"number_order,omitempty" validate:"omitempty,max=3,dive,oneof=mobile direct main"`
}

type GetManyDialerQueuesQuery struct {
	Status *dialingmodel.DialerQueueStatus `json:"status" form:"status" validate:"omitempty,oneof=active paused archived"`
	// Search filters by a case-insensitive substring of the name.
	Search *string `json:"search" form:"search"`
	common.Pagination
	common.Sorting
}

type GetManyDialerQueuesResponse struct {
	Meta common.ResponseMeta        `json:"meta"`
	Data []dialingmodel.DialerQueue `json:"data"`
}
