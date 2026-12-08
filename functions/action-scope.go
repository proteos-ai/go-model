package functionsmodel

// ActionScope distinguishes record-scoped actions (invoked against a
// specific record) from global actions (invoked without a record
// context). Backs the `actions.scope` column.
type ActionScope string

const (
	ActionScopeEntity ActionScope = "entity"
	// ActionScopeEntityBatch marks a BATCH action: invoked against a SET of
	// records of one entity via
	// `POST /api/v1/entities/:entity/actions/:slug/invoke` with a
	// `{record_ids, params}` body. The guest receives the whole id array in
	// ONE invocation (never one dispatch per record) so it can amortise the
	// work — one query, one external call, one aggregate result. Requires an
	// entity slug, exactly like ActionScopeEntity.
	ActionScopeEntityBatch ActionScope = "entity_batch"
	ActionScopeGlobal      ActionScope = "global"
	// ActionScopeConnectorMethod marks the wasm behind one custom-connector
	// method. It is the ONLY connector-specific fact stored on the action:
	// the (connector, method) → action binding lives in the connector
	// manifest's methods (action_slug), not here. This scope excludes the row
	// from the action catalog and rejects it on the user action-invoke routes;
	// it is dispatched only by connector-service via
	// `POST /functions/v1/connector-methods/:slug/invoke`.
	ActionScopeConnectorMethod ActionScope = "connector_method"
	// ActionScopeConnectorMapping marks the wasm of an action connector
	// mapping: one handler that maps a remote object to a record (inbound)
	// and back (outbound). The mapping itself lives in connector-service and
	// names this action by slug (action_slug). Like connector_method the
	// scope keeps the row out of the action catalog and off the user invoke
	// routes; only connector-service's mapping engine dispatches it, via
	// `POST /functions/v1/connector-mappings/:slug/invoke`. The handler is an
	// ordinary action handler (the runAction export), so a module ships it
	// under actions/ with this scope in its action.json.
	ActionScopeConnectorMapping ActionScope = "connector_mapping"
	// ActionScopeConnectorIngest marks the wasm of one ingest handler of a
	// custom connector: webhook, sync, installed or revoked. The connector
	// manifest names it by slug (ingest.<handler>_action_slug). Only
	// connector-service dispatches it, via
	// `POST /functions/v1/connector-ingest/:slug/invoke`: a webhook handler
	// is handed a request nobody authenticated, and a sync handler a live
	// token, so neither may be reachable through the user invoke routes.
	// Like a mapping handler it is an ordinary action handler (the runAction
	// export).
	ActionScopeConnectorIngest ActionScope = "connector_ingest"
)

var ActionScopes = []ActionScope{
	ActionScopeEntity,
	ActionScopeEntityBatch,
	ActionScopeGlobal,
	ActionScopeConnectorMethod,
	ActionScopeConnectorMapping,
	ActionScopeConnectorIngest,
}

// InternalActionScopes are the scopes only connector-service dispatches.
// Their rows are plumbing: hidden from the action catalog unless a caller
// filters for the scope, and never reachable through the user invoke routes.
var InternalActionScopes = []ActionScope{
	ActionScopeConnectorMethod,
	ActionScopeConnectorMapping,
	ActionScopeConnectorIngest,
}

// IsInternal reports whether only connector-service dispatches the scope.
func (scope ActionScope) IsInternal() bool {
	for _, internal := range InternalActionScopes {
		if scope == internal {
			return true
		}
	}
	return false
}

// RequiresEntity reports whether a scope must carry an entity slug.
func (scope ActionScope) RequiresEntity() bool {
	return scope == ActionScopeEntity || scope == ActionScopeEntityBatch
}

func (ActionScope) Enum() []interface{} {
	out := make([]interface{}, len(ActionScopes))
	for i, s := range ActionScopes {
		out[i] = s
	}
	return out
}
