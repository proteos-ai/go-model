// Package platform is the single source of truth for the platform's built-in
// "platform entities" — system resources (users, roles, files, entities, …) that
// are permission targets alongside user-defined entities. It is deliberately
// dependency-neutral (no account/meta coupling) so every service can consume it:
//   - account-service grants the admin role rights over all of them on bootstrap
//   - metadata-service reserves their slugs (users can't create colliding entities)
//   - the frontend mirrors this list to populate the role-permission dropdown
package platform

// PlatformEntity is a built-in system resource that can be a permission target.
// It is referenced by Slug everywhere (permissions key on a free-form entity_slug
// string, so platform and user entities are uniform). Name is the display label
// for the role-permission dropdown.
type PlatformEntity struct {
	Slug string
	Name string
}

// platformEntities is the canonical, complete set of platform entities. Keep this
// list in sync with the TS mirror in packages/sdk-ts (auth/platform-entities.ts).
var platformEntities = []PlatformEntity{
	// Access (account-service)
	{Slug: "organizations", Name: "Organizations"},
	{Slug: "users", Name: "Users"},
	{Slug: "roles", Name: "Roles"},
	{Slug: "user-role-assignments", Name: "User Role Assignments"},
	{Slug: "role-entity-permissions", Name: "Role Entity Permissions"},
	// Teams are the org's structure and a principal that can hold access
	// anywhere a user can. Membership is a separate slug from the team itself:
	// seeing the org chart and changing who is in it are different decisions,
	// and membership is what actually moves access.
	{Slug: "teams", Name: "Teams"},
	{Slug: "team-members", Name: "Team Members"},
	// Profiles are the org's user-types (UI defaults: default app, app
	// visibility; app configurations key on them). ONE per user per org.
	// Managing profiles and assigning them are separate grants, like roles.
	{Slug: "profiles", Name: "Profiles"},
	{Slug: "user-profile-assignments", Name: "User Profile Assignments"},
	// The share audit trail. A distinct grant from the resources it references:
	// seeing WHO a record is shared with is not the same decision as seeing the
	// record.
	// Schema / content (metadata-service)
	{Slug: "entities", Name: "Entities"},
	{Slug: "pages", Name: "Pages"},
	{Slug: "menu-configurations", Name: "Menu Configurations"},
	{Slug: "apps", Name: "Apps"},
	// The typed (app × profile) binding rows: home, menu, agents, record
	// pages. Gated apart from apps — "what a profile sees" is its own decision.
	{Slug: "app-configurations", Name: "App Configurations"},
	{Slug: "components", Name: "Components"},
	{Slug: "lists", Name: "Lists"},
	{Slug: "list-views", Name: "List Views"},
	{Slug: "design-references", Name: "Design References"},
	// A customer hostname bound to the org's public pages (+ its certificate).
	{Slug: "custom-domains", Name: "Custom Domains"},
	// What a custom domain serves: routes to public pages, redirects, head.
	{Slug: "sites", Name: "Sites"},
	// System (metadata-service)
	{Slug: "modules", Name: "Modules"},
	{Slug: "variables", Name: "Variables"},
	{Slug: "deployments", Name: "Deployments"},
	// Records (data-service). Records themselves authorize per entity slug;
	// this is the one record-level platform resource: proposed record writes
	// awaiting review. read = list/get drafts; write = propose, reject and
	// (together with the entity's own write/delete) approve.
	{Slug: EntitySlugRecordDrafts, Name: "Record Drafts"},
	// Stored SQL queries — what the Reports tab saves and shares. Scoped by
	// default: a member with no grant reaches their own queries and those
	// shared with them; the unscoped grant reaches every query in the org.
	{Slug: EntitySlugQueries, Name: "Queries"},
	// Storage (storage-service)
	{Slug: "files", Name: "Files"},
	// Automation (function-service)
	{Slug: "hooks", Name: "Hooks"},
	{Slug: "actions", Name: "Actions"},
	// Workflows (workflow-service)
	{Slug: "workflows", Name: "Workflows"},
	{Slug: "workflow-executions", Name: "Workflow Executions"},
	// Knowledge (knowledge-service)
	{Slug: EntitySlugKnowledgeNodes, Name: "Knowledge Nodes"},
	{Slug: EntitySlugKnowledgeLinks, Name: "Knowledge Links"},
	{Slug: EntitySlugKnowledgeLabels, Name: "Knowledge Labels"},
	{Slug: EntitySlugKnowledgeSpaces, Name: "Knowledge Spaces"},
	// Agent suite (agent-service)
	{Slug: EntitySlugAgents, Name: "Agents"},
	{Slug: EntitySlugPrompts, Name: "Prompts"},
	{Slug: EntitySlugSkills, Name: "Skills"},
	{Slug: EntitySlugTools, Name: "Tools"},
	{Slug: EntitySlugToolsets, Name: "Toolsets"},
	{Slug: EntitySlugMcpServers, Name: "MCP Servers"},
	{Slug: EntitySlugAgentSessions, Name: "Agent Sessions"},
	// Agent flows: module-deployed guided journeys. Org-level configuration —
	// who is offered a flow is its audience, not a row grant.
	{Slug: EntitySlugAgentFlows, Name: "Agent Flows"},
	// Messaging bus (event-service)
	{Slug: "topics", Name: "Topics"},
	{Slug: "events", Name: "Events"},
	// Conversations (conversation-service).
	// NOTE: `connections` is enforced by BOTH conversation-service and
	// connector-service (2026-07 decision) — a connection is the same concept
	// in both (an installed integration instance holding credentials), and
	// conversation connections migrate onto connector-service later. A role
	// granted connections rights therefore governs both services.
	{Slug: "connections", Name: "Connections"},
	{Slug: "conversations", Name: "Conversations"},
	{Slug: "messages", Name: "Messages"},
	{Slug: "agent-listeners", Name: "Agent Listeners"},
	{Slug: "transcriptions", Name: "Transcriptions"},
	{Slug: "glossary-terms", Name: "Glossary Terms"},
	// Mistranscribed terms proposed by the post-transcription review pass,
	// awaiting human accept/reject.
	{Slug: "mistranscribed-terms", Name: "Mistranscribed Terms"},
	// Live speech-to-text (the dictation stream) — `read` opens a stream.
	{Slug: "voice", Name: "Voice"},
	// The person-level identity layer (contacts + contact addresses + merges +
	// permission ledger + erasure requests) — one grant governs the whole
	// aggregate.
	{Slug: "contacts", Name: "Contacts"},
	// Ingest-time filter rules + their drop-audit events — one grant governs
	// the whole aggregate.
	{Slug: "conversation-filters", Name: "Conversation Filters"},
	// The org's conversation taxonomy — read by the pre-summary classifier to
	// type meetings and pick a per-type summary prompt.
	{Slug: "conversation-types", Name: "Conversation Types"},
	// Generic org-shared audience taxonomy; membership lives on the contact
	// (one group per contact). First consumer is tone-of-voice synthesis.
	{Slug: "contact-groups", Name: "Contact Groups"},
	// Tone-of-voice synthesis: per-user setups + the generated instruction
	// profiles — one grant governs the whole aggregate.
	{Slug: "tone-profiles", Name: "Tone Profiles"},
	// Outbound send constraints (windows, connection limits, frequency caps)
	// + their preset catalog.
	{Slug: "sending-rules", Name: "Sending Rules"},
	// Email signatures: the organisation's and each person's own, added below
	// an email's body at send.
	{Slug: "email-signatures", Name: "Email Signatures"},
	// Message templates: reusable messages and snippets, the organisation's
	// and each person's own.
	{Slug: "message-templates", Name: "Message Templates"},
	// The channel_action ledger: acts performed through a connection that are
	// neither a message nor a reaction (LinkedIn invitations, profile visits,
	// InMail) — perform, withdraw, answer.
	{Slug: "channel-actions", Name: "Channel Actions"},
	// The channel_event ledger: provider-observed delivery / engagement events
	// about outbound messages (delivered, bounced, opened, clicked,
	// unsubscribed) — read-only.
	{Slug: "channel-events", Name: "Channel Events"},
	// Conversation briefs: guidance prepared ahead of a conversation (a call, a
	// meeting) with a contact (prepare, revise, discard; binds automatically).
	{Slug: "conversation-briefs", Name: "Conversation Briefs"},
	// Conversation notes: what a person recorded about a conversation (an
	// append log, author-stamped; as visible as the conversation).
	{Slug: "conversation-notes", Name: "Conversation Notes"},
	// Conversation intelligence: the typed questions asked of conversations
	// (definitions), where/when they are evaluated (sets), and the observations
	// they produce incl. their evaluation history (tags).
	{Slug: "conversation-tag-definitions", Name: "Conversation Tag Definitions"},
	{Slug: "conversation-tag-sets", Name: "Conversation Tag Sets"},
	{Slug: "conversation-tags", Name: "Conversation Tags"},
	// Conversation objectives: what a conversation should achieve
	// (definitions — config, phase-pinned, optionally measured) and each
	// definition's standing per conversation (objectives — resolved from the
	// tags and the outcome, persisted as the analytics ledger, read-only).
	{Slug: "conversation-objective-definitions", Name: "Conversation Objective Definitions"},
	{Slug: "conversation-objectives", Name: "Conversation Objectives"},
	// Connectors (connector-service). `connections` above is shared; this is
	// the manifest catalog.
	{Slug: "connectors", Name: "Connectors"},
	// Connector mappings (connector-service): how a connector's remote
	// entities map to entities, with their extensions, links and failures. A
	// slug of its own, because a mapping writes records and writes to the
	// connected system, which reading the connector catalog must not imply.
	{Slug: "connector-mappings", Name: "Connector Mappings"},
	// Scheduling (scheduling-service). The calendar mirror and the base
	// scheduling primitive; business objects (appointments, interviews) live in
	// modules and link back through calendar_event.record.
	{Slug: "calendar-connections", Name: "Calendar Connections"},
	{Slug: "calendars", Name: "Calendars"},
	{Slug: "calendar-events", Name: "Calendar Events"},
	{Slug: "calendar-event-types", Name: "Calendar Event Types"},
	{Slug: "scheduling-links", Name: "Scheduling Links"},
	{Slug: "scheduling-profiles", Name: "Scheduling Profiles"},
	{Slug: "availability-constraints", Name: "Availability Constraints"},
	// Dialing (dialer-service). A dialer queue is ordered outbound work with
	// its calling rules, and its grant covers the queue's items too. A dialer
	// session is one operator's sitting on a queue. A call is one dial attempt.
	{Slug: EntitySlugDialerQueues, Name: "Dialer Queues"},
	{Slug: EntitySlugDialerSessions, Name: "Dialer Sessions"},
	{Slug: EntitySlugCalls, Name: "Calls"},
	// Discovery (discovery-service). What users send Proteos to show how they
	// work: screenshots, recordings and written feedback — ink-annotated
	// frames kept as data. Mass noun: the slug has no plural form.
	{Slug: EntitySlugDiscoveryEvidence, Name: "Discovery Evidence"},
	// Interview definitions: what an admin writes for an agent to conduct (an
	// objective plus questions) and who is invited. The interviews themselves
	// have no slug of their own: whoever reads a definition reads its
	// interviews, and a participant reaches their own by identity.
	{Slug: EntitySlugDiscoveryInterviewDefinitions, Name: "Discovery Interview Definitions"},
	// Enrichment (enrichment-service). An enrichment run fills fields through
	// provider waterfalls on the platform's keys; write = start one.
	{Slug: EntitySlugEnrichmentRuns, Name: "Enrichment Runs"},
	// An enrichment mapping is an entity's enrichment configuration: which
	// attributes get filled, from what, and on which triggers.
	{Slug: EntitySlugEnrichmentMappings, Name: "Enrichment Mappings"},
	// Usage (usage-service). The metering ledger: one record per measured fact
	// (node executions, tag evaluations, tokens…). Read-only and org-level —
	// whoever reads usage reads all of the org's usage, every actor.
	{Slug: EntitySlugUsageRecords, Name: "Usage Records"},
	// Usage limits: the org's limits per meter and period, as stacking
	// contributions (base from code, manual, later modules).
	// Org-level; org roles read, only platform admins write.
	{Slug: EntitySlugUsageLimits, Name: "Usage Limits"},
	// Billing (billing-service). The billing account is the org's billing
	// identity: company, address, VAT ID and its customer at the payment
	// provider. Payment methods are the cards saved on it. Org-level: whoever
	// reads billing reads the whole org's billing.
	{Slug: EntitySlugBillingAccounts, Name: "Billing Accounts"},
	{Slug: EntitySlugPaymentMethods, Name: "Payment Methods"},
	// Invoices are what an org owes, with their payments. Credit grants are
	// the credits an org holds, with their ledger and balance.
	{Slug: EntitySlugInvoices, Name: "Invoices"},
	{Slug: EntitySlugCreditGrants, Name: "Credit Grants"},
}

// dialer-service's slugs, named because its route gates and its repositories'
// owner predicates key off them: a scoped caller reaches the queues they or
// their teams own, the sessions they operate, and the calls of both.
const (
	EntitySlugDialerQueues   = "dialer-queues"
	EntitySlugDialerSessions = "dialer-sessions"
	EntitySlugCalls          = "calls"
)

// enrichment-service gates its routes on these slugs.
const (
	EntitySlugEnrichmentRuns     = "enrichment-runs"
	EntitySlugEnrichmentMappings = "enrichment-mappings"
)

// The knowledge entity slugs, named because code keys off them rather than only
// listing them: knowledge-service gates its routes on them and registers
// knowledge-spaces / knowledge-nodes as share targets, so the string is declared
// once here rather than spelled at every call site.
const (
	EntitySlugKnowledgeNodes  = "knowledge-nodes"
	EntitySlugKnowledgeLinks  = "knowledge-links"
	EntitySlugKnowledgeLabels = "knowledge-labels"
	EntitySlugKnowledgeSpaces = "knowledge-spaces"
)

// Agent suite slugs, declared once for the same reason: agent-service registers
// them as share targets and gates its routes on them.
const (
	EntitySlugAgents        = "agents"
	EntitySlugPrompts       = "prompts"
	EntitySlugSkills        = "skills"
	EntitySlugTools         = "tools"
	EntitySlugToolsets      = "toolsets"
	EntitySlugMcpServers    = "mcp-servers"
	EntitySlugAgentSessions = "agent-sessions"
	EntitySlugAgentFlows    = "agent-flows"
)

// conversation-service's scoped slugs: the three entity types whose
// `*_scoped` twins are enforced there (connections and conversations are
// share targets; messages inherit their conversation's visibility). Shared by
// its repositories and middlewares, which must not import each other.
const (
	EntitySlugConnections   = "connections"
	EntitySlugConversations = "conversations"
	EntitySlugMessages      = "messages"
	// The conversation-linked entities: as visible as the conversation they
	// point at, or (unlinked) as their own owner / connection.
	EntitySlugTranscriptions         = "transcriptions"
	EntitySlugConversationBriefs     = "conversation-briefs"
	EntitySlugConversationNotes      = "conversation-notes"
	EntitySlugChannelActions         = "channel-actions"
	EntitySlugChannelEvents          = "channel-events"
	EntitySlugConversationTags       = "conversation-tags"
	EntitySlugConversationObjectives = "conversation-objectives"
)

// reservedSlugs is the membership set behind IsReserved.
var reservedSlugs = func() map[string]struct{} {
	set := make(map[string]struct{}, len(platformEntities))
	for _, entity := range platformEntities {
		set[entity.Slug] = struct{}{}
	}
	return set
}()

// Entities returns the canonical platform entities (a fresh copy), in display
// order, for callers that need the display metadata (e.g. the role-permission
// dropdown).
func Entities() []PlatformEntity {
	out := make([]PlatformEntity, len(platformEntities))
	copy(out, platformEntities)
	return out
}

// Slugs returns just the platform entity slugs, in canonical order — used by the
// admin bootstrap to grant the admin role rights over every platform entity.
func Slugs() []string {
	out := make([]string, len(platformEntities))
	for i, entity := range platformEntities {
		out[i] = entity.Slug
	}
	return out
}

// IsReserved reports whether a slug belongs to a platform entity. Slugs are
// canonical kebab-case lowercase, so the match is exact. Used to reject
// user-defined entities that would collide with a platform entity.
func IsReserved(slug string) bool {
	_, ok := reservedSlugs[slug]
	return ok
}

// AccessGrantsTable is a physical table the platform claims inside every
// tenant schema (org_<id>): it holds the explicit record shares for that org
// (the same shape knowledge-service's knowledge_access_grants has). It is NOT
// a PlatformEntity — it is not a permission target and must not appear in the
// role-permission dropdown — but the name must still be unclaimable by
// user-defined entities: data-service creates entity tables with
// CREATE TABLE IF NOT EXISTS "<schema>"."<slug>", so an entity with this slug
// would silently adopt the shares table as its record table.
const AccessGrantsTable = "access_grants"

// LegacyAccessGrantsTable is the name the table carried before the rename;
// the tenant sweep renames it in place. Reserved so no entity can claim the
// old name between deploy and sweep. Removable once every environment is
// swept.
const LegacyAccessGrantsTable = "record_shares"

// reservedTableNames is the membership set behind IsReservedTableName — table
// names the platform claims physically inside tenant schemas, distinct from
// reservedSlugs (permission targets).
var reservedTableNames = map[string]struct{}{
	AccessGrantsTable:       {},
	LegacyAccessGrantsTable: {},
}

// IsReservedTableName reports whether a slug collides with a physical table the
// platform claims inside tenant schemas. Checked at entity creation alongside
// IsReserved; kept separate because these names are storage claims, not
// permission targets, and must never surface in permission UIs.
func IsReservedTableName(slug string) bool {
	_, ok := reservedTableNames[slug]
	return ok
}

// discovery-service's slug, named because its middleware and repository key off
// it (the scoped-by-default gate and the owner predicate).
const EntitySlugDiscoveryEvidence = "discovery-evidence"

// discovery-service's interview-definitions slug, named because its route
// gate and its repository's owner predicate key off it.
const EntitySlugDiscoveryInterviewDefinitions = "discovery-interview-definitions"

// data-service's record-drafts slug, named because its route gate keys off it.
const EntitySlugRecordDrafts = "record-drafts"

// data-service's stored-queries slug, named because its route gate, its
// repository's visibility predicate and its share target key off it.
const EntitySlugQueries = "queries"

// usage-service's slug, named because its read gate keys off it.
const EntitySlugUsageRecords = "usage-records"

// usage-service's usage-limits slug, named because its read gate keys off it.
const EntitySlugUsageLimits = "usage-limits"

// billing-service's slugs, named because its route gates key off them.
const (
	EntitySlugBillingAccounts = "billing-accounts"
	EntitySlugPaymentMethods  = "payment-methods"
	EntitySlugInvoices        = "invoices"
	EntitySlugCreditGrants    = "credit-grants"
)
