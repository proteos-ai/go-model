package conversationmodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// ConversationTagSet describes WHERE and WHEN a group of tag definitions is
// evaluated. A conversation matches a set when every NON-EMPTY selector
// contains it: Channels, the connection selector (ConnectionIds and/or
// TeamSlugs — see SelectsConnection), TypeKeys (an empty conversation
// type_key never matches a type-scoped set, so type-scoped sets only apply
// once a conversation has been classified). At least one of channels,
// connection_ids, team_slugs or type_keys must be non-empty — tagging is opt-in, never org-wide by accident. Directions and
// IncludeAutomated are message-level filters on top (which messages arm / are
// judged), not conversation selectors. Matched sets
// union their definition keys; timing takes the minimum quiet window and max
// wait over the matched sets that evaluate in realtime. Keyed (org_id, key)
// and module-deployable (conversation-tag-sets/<key>.json).
type ConversationTagSet struct {
	OrgId string `json:"org_id"`
	Key   string `json:"key" sortable:""`
	Name  string `json:"name" sortable:""`
	// DefinitionKeys lists the definitions this set evaluates (≥ 1; each must
	// exist in the org at write time — a definition deleted later is skipped).
	DefinitionKeys []string  `json:"definition_keys"`
	Channels       []Channel `json:"channels"`
	ConnectionIds  []string  `json:"connection_ids"`
	// TeamSlugs scopes the set to the connections owned by members of these
	// platform teams (user-scoped connections only — an org-scoped connection
	// has no owner and never belongs to a team).
	TeamSlugs []string `json:"team_slugs"`
	// TeamConnectionIds is SERVER-OWNED and read-only: the ids of the org's
	// connections owned by a member of one of TeamSlugs, resolved when the set
	// is saved and re-resolved when a connection or a team membership changes.
	// Never accepted in a request; never touches the user-authored
	// ConnectionIds.
	TeamConnectionIds []string `json:"team_connection_ids"`
	TypeKeys          []string `json:"type_keys"`
	// Directions narrows which NEW messages arm a realtime evaluation (and
	// which messages a completion evaluation judges for message/span scope):
	// inbound only, outbound only, or both when empty. A definition's own
	// Directions narrows further.
	Directions []MessageDirection `json:"directions"`
	// IncludeAutomated is the second message-level filter, read the same way
	// as Directions: false (the default) means a message marked is_automated
	// neither arms a realtime evaluation nor is judged for message/span
	// scope — it stays readable as context. true treats it like any other
	// message.
	IncludeAutomated bool `json:"include_automated"`
	// EvaluateOn is a non-empty subset of [realtime, completion]: realtime =
	// the debounced window after new messages arrive; completion = once the
	// conversation completed (final transcript + summary for spoken media, End
	// for the rest). Manual evaluations ignore it.
	EvaluateOn []ConversationTagTrigger `json:"evaluate_on"`
	// QuietWindowSeconds: a realtime evaluation fires this long after the LAST
	// new message (default 90, min 5). MaxWaitSeconds bounds the wait since the
	// FIRST unjudged message (default 600, ≥ quiet window) so a busy stream is
	// still tagged periodically.
	QuietWindowSeconds int  `json:"quiet_window_seconds"`
	MaxWaitSeconds     int  `json:"max_wait_seconds"`
	IsEnabled          bool `json:"is_enabled"`
	// ModuleSlug attributes the set to the module that deployed it; empty =
	// not module-owned.
	ModuleSlug string         `json:"module_slug,omitempty"`
	CreatedAt  time.Time      `json:"created_at" sortable:""`
	CreatedBy  common.UserRef `json:"created_by"`
	UpdatedAt  time.Time      `json:"updated_at" sortable:""`
	UpdatedBy  common.UserRef `json:"updated_by"`
}

// Defaults for a tag set's realtime timing when a request leaves them unset.
const (
	ConversationTagSetDefaultQuietWindowSeconds = 90
	ConversationTagSetMinQuietWindowSeconds     = 5
	ConversationTagSetDefaultMaxWaitSeconds     = 600
)

// EvaluatesOn reports whether the set subscribes to the automatic trigger.
func (set ConversationTagSet) EvaluatesOn(trigger ConversationTagTrigger) bool {
	for _, entry := range set.EvaluateOn {
		if entry == trigger {
			return true
		}
	}
	return false
}

// ArmsOn reports whether a message of the direction may arm a realtime
// evaluation under this set (empty Directions = any).
func (set ConversationTagSet) ArmsOn(direction MessageDirection) bool {
	if len(set.Directions) == 0 {
		return true
	}
	for _, entry := range set.Directions {
		if entry == direction {
			return true
		}
	}
	return false
}

// ArmsOnAutomated reports whether a message with the given automated mark may
// arm a realtime evaluation under this set: a message nobody marked always
// may, a marked one only when the set includes automated messages.
func (set ConversationTagSet) ArmsOnAutomated(isAutomated bool) bool {
	return !isAutomated || set.IncludeAutomated
}

// HasConnectionSelector reports whether the set narrows by connection: either
// explicit connection_ids or team_slugs. A team-scoped set keeps its selector
// active even when its resolution is empty, so it then matches nothing rather
// than every connection.
func (set ConversationTagSet) HasConnectionSelector() bool {
	return len(set.ConnectionIds) > 0 || len(set.TeamSlugs) > 0
}

// SelectsConnection is THE connection-selector rule: no selector accepts
// every connection; otherwise the connection must be in ConnectionIds ∪
// TeamConnectionIds.
func (set ConversationTagSet) SelectsConnection(connectionId string) bool {
	if !set.HasConnectionSelector() {
		return true
	}
	for _, id := range set.ConnectionIds {
		if id == connectionId {
			return true
		}
	}
	for _, id := range set.TeamConnectionIds {
		if id == connectionId {
			return true
		}
	}
	return false
}
