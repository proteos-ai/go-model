package workflowmodel

import (
	"encoding/json"
	"fmt"
	"strings"

	"go.proteos.ai/model/common"
	metamodel "go.proteos.ai/model/meta"
)

// NodeType identifies a node's registered type in the node catalog. Catalog
// types follow `<package>.<node>` (e.g. "proteos-nodes-core.http-request");
// engine-native trigger types keep their legacy `trigger.<kind>` keys. The
// pairing of NodeType and WorkflowNode.TypeVersion selects one registered
// NodeDescriptor.
type NodeType string

const (
	NodeTypeTriggerCron    NodeType = "trigger.cron"
	NodeTypeTriggerManual  NodeType = "trigger.manual"
	NodeTypeTriggerWebhook NodeType = "trigger.webhook"
	// NodeTypeTriggerEvent is the RECORD event trigger (entity + verbs). The
	// generic bus-topic trigger is NodeTypeTriggerPlatformEvent.
	NodeTypeTriggerEvent         NodeType = "trigger.event"
	NodeTypeTriggerMessage       NodeType = "trigger.message"
	NodeTypeTriggerConnector     NodeType = "trigger.connector"
	NodeTypeTriggerPlatformEvent NodeType = "trigger.platform-event"
	// NodeTypeTriggerCalendarEvent is the dedicated trigger over the
	// calendar_event.events topic: it knows the calendar event's headers and
	// fields, where the generic platform-event trigger matches type only.
	NodeTypeTriggerCalendarEvent NodeType = "trigger.calendar-event"
	NodeTypeActionAgent          NodeType = "action.agent"
	// NodeTypeModelCall is the host-executed model-call node — typed here (unlike
	// the other catalog nodes) because workflow-service validates its parameters
	// at save time.
	NodeTypeModelCall NodeType = "proteos-nodes-core.model-call"
	// NodeTypeModelDecide is the host-executed model-decide node — typed here for
	// the same reason: its question map is validated at save time so a half-built
	// question cannot be saved and fail at execution.
	NodeTypeModelDecide NodeType = "proteos-nodes-core.model-decide"
)

// Interpreter intrinsics — catalog-registered node types the interpreter
// executes itself (never dispatched to a node host).
const (
	NodeTypeWait            NodeType = "proteos-nodes-core.wait"
	NodeTypeExecuteWorkflow NodeType = "proteos-nodes-core.execute-workflow"
)

// IsTriggerType reports whether a node type is a trigger (starts an execution)
// rather than an action.
func IsTriggerType(nodeType NodeType) bool {
	return strings.HasPrefix(string(nodeType), "trigger.")
}

// IsIntrinsicType reports whether the interpreter executes this type itself
// (Temporal timer / child workflow) instead of dispatching an ExecuteNode
// activity.
func IsIntrinsicType(nodeType NodeType) bool {
	return nodeType == NodeTypeWait || nodeType == NodeTypeExecuteWorkflow
}

// SplitTypeKey splits a `<package>.<node>` type key into package and node name.
// The node name is the segment after the LAST dot (package names may not
// contain dots; node names may not either, so this is exact for well-formed
// keys and degrades safely for legacy `trigger.<kind>` keys).
func SplitTypeKey(nodeType NodeType) (pkg string, name string) {
	key := string(nodeType)
	index := strings.LastIndex(key, ".")
	if index < 0 {
		return "", key
	}
	return key[:index], key[index+1:]
}

// OnErrorPolicy selects how the interpreter routes a failed node run.
type OnErrorPolicy string

const (
	// OnErrorStop fails the execution (default; the zero value means stop).
	OnErrorStop OnErrorPolicy = "stop"
	// OnErrorContinue passes the node's input items through unchanged to its
	// main output and continues.
	OnErrorContinue OnErrorPolicy = "continue"
	// OnErrorContinueErrorOutput routes the failure to the node's implicit
	// `error` output port: one item per input item, the input's json plus an
	// `error` object (code, message, details, is_user_error) — see ErrorItems.
	// Every non-trigger node has the port; descriptors never declare it.
	OnErrorContinueErrorOutput OnErrorPolicy = "continue_error_output"
)

// NodeRetryPolicy is the per-node activity retry policy. MaxAttempts 1 disables
// retries (for non-idempotent nodes); zero values fall back to the descriptor's
// defaults, then the engine defaults.
type NodeRetryPolicy struct {
	MaxAttempts    int `json:"max_attempts,omitempty"`
	BackoffSeconds int `json:"backoff_seconds,omitempty"`
}

// WorkflowGraph is the v2 node graph: nodes plus port-addressed directed
// connections, stored verbatim as JSONB on the workflow_versions row. PinData
// carries editor-only per-node pinned output items (keyed by node id) used for
// partial executions; the production interpreter ignores it unless a run
// explicitly opts in.
type WorkflowGraph struct {
	Nodes       []WorkflowNode       `json:"nodes"`
	Connections []WorkflowConnection `json:"connections"`
	PinData     map[string][]Item    `json:"pin_data,omitempty"`
}

// WorkflowNode is one step in the graph. Parameters holds the RAW parameter
// values for the node's descriptor properties (Liquid expressions unresolved —
// resolution happens at ExecuteNode time, never in the interpreter).
type WorkflowNode struct {
	Id             string            `json:"id"`
	Type           NodeType          `json:"type"`
	TypeVersion    int               `json:"type_version,omitempty"`
	Name           string            `json:"name"`
	Parameters     json.RawMessage   `json:"parameters,omitempty"`
	CredentialRefs map[string]string `json:"credential_refs,omitempty"`
	Position       *NodePosition     `json:"position,omitempty"`
	IsDisabled     bool              `json:"is_disabled,omitempty"`
	Notes          string            `json:"notes,omitempty"`
	OnError        OnErrorPolicy     `json:"on_error,omitempty"`
	Retry          *NodeRetryPolicy  `json:"retry,omitempty"`
}

// NodePosition is the optional editor coordinate of a node (cosmetic; ignored by
// the executor).
type NodePosition struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// DefaultPort is the single-port key used when a connection endpoint omits the
// port (and by the v1→v2 graph upgrade).
const DefaultPort = "main"

// ErrorPort is the reserved output-port key every non-trigger node implicitly
// has; the on_error=continue_error_output policy routes the failed run's error
// items to it. Descriptors may not declare an output with this key.
const ErrorPort = "error"

// ConnectionEndpoint addresses one side of a connection: a node by id and one of
// its ports by key. Connections are id-keyed (renaming a node never breaks the
// graph) and port-keyed (never index-keyed).
//
// Wire compat: v1 stored connections as bare node-id strings
// (`{"from": "n1", "to": "n2"}`); UnmarshalJSON upgrades that shorthand to
// `{node_id: "n1", port: "main"}` so pre-v2 graphs load without a data
// migration and normalize to the object form on next save.
type ConnectionEndpoint struct {
	NodeId string `json:"node_id"`
	Port   string `json:"port"`
}

// UnmarshalJSON accepts both the v2 object form and the v1 node-id string form.
func (endpoint *ConnectionEndpoint) UnmarshalJSON(data []byte) error {
	var nodeId string
	if err := json.Unmarshal(data, &nodeId); err == nil {
		endpoint.NodeId = nodeId
		endpoint.Port = DefaultPort
		return nil
	}
	type endpointAlias ConnectionEndpoint
	var alias endpointAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return fmt.Errorf("connection endpoint must be a node id string or {node_id, port}: %w", err)
	}
	if alias.Port == "" {
		alias.Port = DefaultPort
	}
	*endpoint = ConnectionEndpoint(alias)
	return nil
}

// WorkflowConnection is a directed edge from one node's output port to another
// node's input port.
type WorkflowConnection struct {
	From ConnectionEndpoint `json:"from"`
	To   ConnectionEndpoint `json:"to"`
}

// ── Engine-native trigger parameters ────────────────────────────────────────
//
// Trigger nodes are executed by workflow-service itself (cron schedules, webhook
// endpoint, event/message consumers, manual runs); their parameters stay typed
// Go structs. Action/transform/flow node parameters are descriptor-driven and
// remain raw JSON on the node.

// CronTriggerParams fires the workflow on a recurring cron schedule. Temporal
// owns the actual schedule; CronExpression + Timezone are handed to it verbatim.
type CronTriggerParams struct {
	CronExpression string `json:"cron_expression"`
	Timezone       string `json:"timezone"`
}

// ManualTriggerParams configures the explicit "run now" trigger. InputSchema
// declares the typed inputs a manual run may (or must) provide; validated
// inputs become the trigger item's json so downstream expressions address them
// as {{ $json.<name> }}. Empty = the run takes no inputs.
type ManualTriggerParams struct {
	InputSchema []metamodel.Attribute `json:"input_schema,omitempty"`
}

// WebhookTriggerParams fires the workflow when its opaque token is POSTed to
// /workflows/v1/webhooks/:token. The token is generated server-side.
type WebhookTriggerParams struct {
	Token string `json:"token"`
}

// EventTriggerParams fires the workflow on a record-change event for EntitySlug
// matching one of Verbs (created|updated|deleted), consumed off the org event bus.
//
// Filter narrows which events fire: the event's record must satisfy it, and an
// event that does not starts no execution at all. It is the platform filter
// group over the entity's own fields — a relation hop (company_id.name) never
// matches, since the event carries the relation's id, not the related record.
// Nil fires on every event.
//
// FilterUpdateMode says how Filter reads an updated event; created and deleted
// events only ever have the one record to test. Empty means matches.
type EventTriggerParams struct {
	EntitySlug       string              `json:"entity_slug"`
	Verbs            []string            `json:"verbs"`
	Filter           *common.FilterGroup `json:"filter,omitempty"`
	FilterUpdateMode FilterUpdateMode    `json:"filter_update_mode,omitempty"`
}

// FilterUpdateMode is how a record event trigger's filter reads an update.
type FilterUpdateMode string

const (
	// FilterUpdateModeMatches fires on every update whose updated record
	// satisfies the filter — also the next edit of a record that already did.
	FilterUpdateModeMatches FilterUpdateMode = "matches"
	// FilterUpdateModeStartsMatching fires only on the update that moves the
	// record into the filter: the updated record satisfies it and the record
	// before the update did not.
	FilterUpdateModeStartsMatching FilterUpdateMode = "starts_matching"
)

// MessageTriggerParams fires the workflow on a conversation-service message
// event. Direction defaults to inbound (outbound events are usually the
// workflow's own sends). Channels/ConnectionId narrow the match; EventTypes
// defaults to ["message.created"].
type MessageTriggerParams struct {
	Direction    string   `json:"direction,omitempty"`
	Channels     []string `json:"channels,omitempty"`
	ConnectionId string   `json:"connection_id,omitempty"`
	EventTypes   []string `json:"event_types,omitempty"`
}

// ConnectorTriggerParams fires the workflow on a connector-service
// connector_event.received event — a pre-built connector received an event
// from the system it connects to, by webhook or by sweep (a Google Calendar
// event edited, an Intercom conversation replied to, …).
// ConnectorKey/ConnectionId narrow the match (all when empty). The connector
// event becomes the trigger item.
type ConnectorTriggerParams struct {
	ConnectorKey string `json:"connector_key,omitempty"`
	ConnectionId string `json:"connection_id,omitempty"`
}

// PlatformEventTriggerParams fires the workflow when an event whose type is in
// EventTypes arrives on the named platform bus topic. Unlike EventTriggerParams
// (records only), any PerOrg topic in the event catalog is a valid target. The
// event payload becomes the trigger item.
//
// EventTypes may hold the single wildcard "*" to match every type on the topic
// — custom topics published by the events-publish node have no catalogued type
// list, so there is nothing to enumerate.
type PlatformEventTriggerParams struct {
	Topic      string   `json:"topic"`
	EventTypes []string `json:"event_types"`
}

// PlatformEventWildcard matches any event type on the subscribed topic.
const PlatformEventWildcard = "*"

// CalendarEventTriggerParams fires the workflow on a scheduling-service
// calendar event (calendar_event.created | updated | deleted; a cancellation
// is published as deleted). The calendar event becomes the trigger item.
//
// EventTypes defaults to ["calendar_event.created"]. Events imported while a
// calendar is first connected (the backfill) fire only when
// IsBackfillIncluded. TypeKeys / LinkKeys narrow to events scheduled through
// one of those calendar event types / scheduling links (all when empty).
//
// Filter narrows further on the calendar event's fields: an event that does
// not satisfy it starts no execution at all. Nil fires on every event the
// other parameters let through.
type CalendarEventTriggerParams struct {
	EventTypes         []string            `json:"event_types,omitempty"`
	IsBackfillIncluded bool                `json:"is_backfill_included,omitempty"`
	TypeKeys           []string            `json:"type_keys,omitempty"`
	LinkKeys           []string            `json:"link_keys,omitempty"`
	Filter             *common.FilterGroup `json:"filter,omitempty"`
}

// AgentActionParams runs an agent (in agent-service) and waits for it to finish.
// The parameters are flat (descriptor-driven form fields, gated by
// display_options on kickoff_type / *_source), not the former nested kickoff
// union — the nested AgentKickoff below survives only as the normalized
// execution shape the node builds from these fields. Renames from the nested
// wire shape: kickoff.type → kickoff_type; the message slot's source/prompt_key
// gained a message_ prefix (they now sit flat beside the outcome fields);
// rubric.{type,content,file_id} → rubric_type/rubric_content/rubric_file_id.
//
// OutputSchema declares the node's structured output as platform attributes
// (converted to JSON Schema at run time and enforced via the set_output client
// tool); IsOutputRequired makes the run fail when the agent finishes without
// setting it.
type AgentActionParams struct {
	AgentKey                string                `json:"agent_key"`
	KickoffType             KickoffType           `json:"kickoff_type"`
	MessageSource           KickoffSource         `json:"message_source,omitempty"`
	MessageText             string                `json:"message_text,omitempty"`
	MessagePromptKey        string                `json:"message_prompt_key,omitempty"`
	MessagePromptInputs     map[string]any        `json:"message_prompt_inputs,omitempty"`
	DescriptionSource       KickoffSource         `json:"description_source,omitempty"`
	Description             string                `json:"description,omitempty"`
	DescriptionPromptKey    string                `json:"description_prompt_key,omitempty"`
	DescriptionPromptInputs map[string]any        `json:"description_prompt_inputs,omitempty"`
	RubricSource            KickoffSource         `json:"rubric_source,omitempty"`
	RubricType              string                `json:"rubric_type,omitempty"` // "text" | "file"
	RubricContent           string                `json:"rubric_content,omitempty"`
	RubricFileId            string                `json:"rubric_file_id,omitempty"`
	RubricPromptKey         string                `json:"rubric_prompt_key,omitempty"`
	RubricPromptInputs      map[string]any        `json:"rubric_prompt_inputs,omitempty"`
	MaxIterations           *int                  `json:"max_iterations,omitempty"`
	OutputSchema            []metamodel.Attribute `json:"output_schema,omitempty"`
	IsOutputRequired        bool                  `json:"is_output_required,omitempty"`
}

// KickoffType discriminates how an agent node starts the agent.
type KickoffType string

const (
	KickoffTypeMessage KickoffType = "message"
	KickoffTypeOutcome KickoffType = "outcome"
)

// KickoffSource selects where a kickoff draws its instruction text from: typed
// inline ("manual"), or resolved from a reusable agent-service Prompt by key
// ("prompt") at execution time. Empty defaults to manual (backward compatible).
type KickoffSource string

const (
	KickoffSourceManual KickoffSource = "manual"
	KickoffSourcePrompt KickoffSource = "prompt"
)

// AgentKickoff is the tagged union of agent-node kickoffs — the NORMALIZED
// execution shape the node builds from the flat AgentActionParams (expressions
// resolved, prompts folded in). Exactly one of Message / Outcome is populated,
// selected by Type. It is not a wire params shape.
type AgentKickoff struct {
	Type    KickoffType     `json:"type"`
	Message *MessageKickoff `json:"message,omitempty"`
	Outcome *OutcomeKickoff `json:"outcome,omitempty"`
}

// MessageKickoff starts the agent with a user.message. When Source is "prompt"
// the message text is resolved from the Prompt named by PromptKey at execution
// time; otherwise Content is the raw content blocks array forwarded verbatim as
// the agent-service user.message payload.
type MessageKickoff struct {
	Source    KickoffSource   `json:"source,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
	PromptKey string          `json:"prompt_key,omitempty"`
}

// OutcomeKickoff starts the agent with a user.define_outcome — Anthropic Managed
// Agents runs the grade/iterate loop server-side against Rubric. The Description
// and Rubric are independently sourced: each is typed inline ("manual") or
// resolved from a reusable Prompt by its *PromptKey ("prompt") at execution time.
type OutcomeKickoff struct {
	DescriptionSource    KickoffSource `json:"description_source,omitempty"`
	Description          string        `json:"description,omitempty"`
	DescriptionPromptKey string        `json:"description_prompt_key,omitempty"`
	RubricSource         KickoffSource `json:"rubric_source,omitempty"`
	Rubric               OutcomeRubric `json:"rubric"`
	RubricPromptKey      string        `json:"rubric_prompt_key,omitempty"`
	MaxIterations        *int          `json:"max_iterations,omitempty"`
}

// OutcomeRubric is the grading rubric for an outcome kickoff: inline text or a
// reference to an uploaded file.
type OutcomeRubric struct {
	Type    string `json:"type"` // "text" | "file"
	Content string `json:"content,omitempty"`
	FileId  string `json:"file_id,omitempty"`
}

// DecodeAgentActionParams decodes an action.agent node's raw parameters.
func DecodeAgentActionParams(raw json.RawMessage) (AgentActionParams, error) {
	var params AgentActionParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return AgentActionParams{}, err
	}
	return params, nil
}

// ModelCallActionParams is the flat, descriptor-driven parameter shape of the
// proteos-nodes-core.model-call node: one stateless LLM call per input item.
// The prompt and the optional system instruction are independently sourced —
// typed inline ("manual", Liquid-resolved per item) or resolved from a reusable
// Prompt by key ("prompt"; a prompt with declared inputs is materialized from
// the sibling *_prompt_inputs values, one without passes through verbatim).
// When HasStructuredOutput is set,
// OutputSchema declares the reply's shape as platform attributes: generation is
// schema-constrained (forced tool) AND the node validates the returned JSON,
// failing the item after one automatic repair attempt.
type ModelCallActionParams struct {
	ModelId             string                `json:"model_id,omitempty"` // empty = service default
	Temperature         *float64              `json:"temperature,omitempty"`
	MaxTokens           *int                  `json:"max_tokens,omitempty"`
	PromptSource        KickoffSource         `json:"prompt_source,omitempty"`
	PromptText          string                `json:"prompt_text,omitempty"`
	PromptKey           string                `json:"prompt_key,omitempty"`
	PromptInputs        map[string]any        `json:"prompt_inputs,omitempty"`
	SystemSource        SystemSource          `json:"system_source,omitempty"`
	SystemText          string                `json:"system_text,omitempty"`
	SystemPromptKey     string                `json:"system_prompt_key,omitempty"`
	SystemPromptInputs  map[string]any        `json:"system_prompt_inputs,omitempty"`
	HasStructuredOutput bool                  `json:"has_structured_output,omitempty"`
	OutputSchema        []metamodel.Attribute `json:"output_schema,omitempty"`
}

// SystemSource selects where a model call's optional system instruction comes
// from. Empty defaults to none (backward compatible).
type SystemSource string

const (
	SystemSourceNone   SystemSource = "none"
	SystemSourceManual SystemSource = "manual"
	SystemSourcePrompt SystemSource = "prompt"
)

// DecodeModelCallActionParams decodes a model-call node's raw parameters.
func DecodeModelCallActionParams(raw json.RawMessage) (ModelCallActionParams, error) {
	var params ModelCallActionParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return ModelCallActionParams{}, err
	}
	return params, nil
}

// ModelDecideActionParams are the model-decide node's parameters: the text-only
// state under judgment (a JSON string | object | array, or a Liquid expression
// string) and the caller-keyed question map (or a whole-value Liquid expression
// string). Both stay raw here — questions decode into the typed
// agentmodel.DecisionQuestions union when validated or executed.
type ModelDecideActionParams struct {
	ModelId   string          `json:"model_id,omitempty"` // empty = service default decision model
	State     json.RawMessage `json:"state,omitempty"`
	Questions json.RawMessage `json:"questions,omitempty"`
}

// DecodeModelDecideActionParams decodes a model-decide node's raw parameters.
// Empty parameters decode to the zero value.
func DecodeModelDecideActionParams(raw json.RawMessage) (ModelDecideActionParams, error) {
	if len(raw) == 0 {
		return ModelDecideActionParams{}, nil
	}
	var params ModelDecideActionParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return ModelDecideActionParams{}, err
	}
	return params, nil
}

// DecodeManualTriggerParams decodes a trigger.manual node's raw parameters.
// Empty parameters (the pre-input_schema shape) decode to the zero value.
func DecodeManualTriggerParams(raw json.RawMessage) (ManualTriggerParams, error) {
	if len(raw) == 0 {
		return ManualTriggerParams{}, nil
	}
	var params ManualTriggerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return ManualTriggerParams{}, err
	}
	return params, nil
}

// ManualTriggerInputSchema returns the input_schema of the graph's
// trigger.manual node — what a manual run (and a trigger page) binds to.
// hasManualTrigger is false when the graph has no manual trigger at all; a
// manual trigger without a schema yields an empty, non-nil slice.
func (graph WorkflowGraph) ManualTriggerInputSchema() (schema []metamodel.Attribute, hasManualTrigger bool, err error) {
	for _, node := range graph.Nodes {
		if node.Type != NodeTypeTriggerManual {
			continue
		}
		params, err := DecodeManualTriggerParams(node.Parameters)
		if err != nil {
			return nil, true, err
		}
		if params.InputSchema == nil {
			return []metamodel.Attribute{}, true, nil
		}
		return params.InputSchema, true, nil
	}
	return nil, false, nil
}

// DecodeCronTriggerParams decodes a trigger.cron node's raw parameters.
func DecodeCronTriggerParams(raw json.RawMessage) (CronTriggerParams, error) {
	var params CronTriggerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return CronTriggerParams{}, err
	}
	return params, nil
}

// DecodeWebhookTriggerParams decodes a trigger.webhook node's raw parameters.
func DecodeWebhookTriggerParams(raw json.RawMessage) (WebhookTriggerParams, error) {
	var params WebhookTriggerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return WebhookTriggerParams{}, err
	}
	return params, nil
}

// DecodeEventTriggerParams decodes a trigger.event node's raw parameters.
func DecodeEventTriggerParams(raw json.RawMessage) (EventTriggerParams, error) {
	var params EventTriggerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return EventTriggerParams{}, err
	}
	return params, nil
}

// DecodePlatformEventTriggerParams decodes a trigger.platform-event node's raw
// parameters.
func DecodePlatformEventTriggerParams(raw json.RawMessage) (PlatformEventTriggerParams, error) {
	var params PlatformEventTriggerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return PlatformEventTriggerParams{}, err
	}
	return params, nil
}

// DecodeCalendarEventTriggerParams decodes a trigger.calendar-event node's raw
// parameters.
func DecodeCalendarEventTriggerParams(raw json.RawMessage) (CalendarEventTriggerParams, error) {
	var params CalendarEventTriggerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return CalendarEventTriggerParams{}, err
	}
	return params, nil
}

// DecodeMessageTriggerParams decodes a trigger.message node's raw parameters.
func DecodeMessageTriggerParams(raw json.RawMessage) (MessageTriggerParams, error) {
	var params MessageTriggerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return MessageTriggerParams{}, err
	}
	return params, nil
}

// DecodeConnectorTriggerParams decodes a trigger.connector node's raw parameters.
func DecodeConnectorTriggerParams(raw json.RawMessage) (ConnectorTriggerParams, error) {
	var params ConnectorTriggerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return ConnectorTriggerParams{}, err
	}
	return params, nil
}
