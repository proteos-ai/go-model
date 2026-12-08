package connectormodel

import (
	"encoding/json"
)

// RemoteEntityKeyAny is the key of the one declaration that covers every
// remote entity without a declaration of its own — for vendors whose entities
// differ per customer (Salesforce sObjects, custom objects). Its templates
// take the entity's name from the `remote_entity` variable.
const RemoteEntityKeyAny = "*"

// RemoteEntityDeclaration says which of a connector's methods are the CRUD
// verbs of one remote entity, and where an entity's id and version sit. It is
// only an index: execution still goes through plain methods, in the vendor's
// own words. Connector mappings read it so they do not repeat method names and
// param shapes.
//
// Every `Params` is a template: a JSON value whose strings are Liquid, where a
// string that is exactly one `{{ expression }}` yields the expression's typed
// value. The variables are:
//
//   - remote_entity: the entity's name, the `remote_entity` event header
//   - remote_id: the entity's id in the connected system
//   - fields: the mapped values, shaped by their remote_field paths
//   - match: one match key — match.remote_field and match.value
//   - record: the platform record (outbound only)
type RemoteEntityDeclaration struct {
	// Key is the `remote_entity` header value ("contacts", "Account"), or
	// RemoteEntityKeyAny.
	Key string `json:"key"`
	// IdPath and VersionPath are dot-paths into the entity: its id and its
	// modification stamp (ISO 8601 or epoch milliseconds). An entity without
	// a version is not guarded against out-of-order events.
	IdPath      string `json:"id_path"`
	VersionPath string `json:"version_path,omitempty"`
	// DeletedVersionPath is where a deletion event holds the time of the
	// deletion, as dot-paths into the EVENT (a deletion carries no entity);
	// the first path present wins. A connector whose deletions arrive in more
	// than one vendor shape lists one path per shape.
	DeletedVersionPath RemotePaths `json:"deleted_version_path,omitempty"`
	// Actions maps the vendor's action (the `action` event header) to a verb.
	// An action that is not listed starts nothing; an event without an action
	// (a sweep find) counts as updated.
	Actions    map[string]RemoteEntityVerb `json:"actions,omitempty"`
	Operations RemoteEntityOperations      `json:"operations"`
	// Fields says how to list the entity's fields; List how to list a
	// connection's entities (RemoteEntityKeyAny only).
	Fields *RemoteEntityFieldsBinding `json:"fields,omitempty"`
	List   *RemoteEntityListBinding   `json:"list,omitempty"`
}

// RemoteEntityVerb is what happened to a remote entity, in the three verbs
// record events already use.
type RemoteEntityVerb string

const (
	RemoteEntityVerbCreated RemoteEntityVerb = "created"
	RemoteEntityVerbUpdated RemoteEntityVerb = "updated"
	RemoteEntityVerbDeleted RemoteEntityVerb = "deleted"
)

// IsValid reports whether the verb is one of the three.
func (verb RemoteEntityVerb) IsValid() bool {
	switch verb {
	case RemoteEntityVerbCreated, RemoteEntityVerbUpdated, RemoteEntityVerbDeleted:
		return true
	}
	return false
}

// RemoteEntityOperations binds the verbs to methods. An operation the
// connector has no method for stays nil (HubSpot has no delete).
type RemoteEntityOperations struct {
	Get    *MethodBinding `json:"get,omitempty"`
	Create *MethodBinding `json:"create,omitempty"`
	Update *MethodBinding `json:"update,omitempty"`
	Delete *MethodBinding `json:"delete,omitempty"`
	// Search finds an entity by ONE match key. The template passes the field
	// and the value as params; the method builds the vendor's query, so a
	// record value never becomes query text.
	Search *MethodBinding `json:"search,omitempty"`
}

// MethodBinding is one method call: the method's key and its params template.
type MethodBinding struct {
	Method string         `json:"method"`
	Params map[string]any `json:"params,omitempty"`
	// IsIdempotent marks a create that is safe to call again with the same
	// params — a vendor upsert keyed by a field the vendor keeps unique. A
	// retried create then skips the search. Create only.
	IsIdempotent bool `json:"is_idempotent,omitempty"`
	// ItemsPath is the dot-path to the list of found entities in the
	// method's result ("results"). Empty means the result is the list.
	// Search only.
	ItemsPath string `json:"items_path,omitempty"`
	// IdPath is where a found item holds the entity's id when the search
	// answers another shape than the entity ("item.id"). Empty means the
	// entity's own id_path. The entity then needs a get operation, because
	// the found item cannot stand in for the object. Search only.
	IdPath string `json:"id_path,omitempty"`
	// HasMergedFields puts the mapped fields at the top level of the params,
	// next to what the template yields, for a method that takes an entity's
	// fields as its own params. A key of the template wins over a field of
	// the same name. Create and update only.
	HasMergedFields bool `json:"has_merged_fields,omitempty"`
}

// RemoteEntityFieldsBinding says how to list an entity's fields: the method,
// where the list sits in its result, and where each item holds what. Key is a
// Liquid template over one item that yields the path an attribute mapping uses as
// remote_field ("properties.{{ name }}"), so a listed field lines up with the
// mappings without translation.
type RemoteEntityFieldsBinding struct {
	Method      string         `json:"method"`
	Params      map[string]any `json:"params,omitempty"`
	ItemsPath   string         `json:"items_path,omitempty"`
	Key         string         `json:"key"`
	LabelPath   string         `json:"label_path,omitempty"`
	TypePath    string         `json:"type_path,omitempty"`
	OptionsPath string         `json:"options_path,omitempty"`
}

// RemoteEntityListBinding says how to list a connection's remote entities.
// Key is a Liquid template over one item that yields the entity's name.
type RemoteEntityListBinding struct {
	Method    string         `json:"method"`
	Params    map[string]any `json:"params,omitempty"`
	ItemsPath string         `json:"items_path,omitempty"`
	Key       string         `json:"key"`
	LabelPath string         `json:"label_path,omitempty"`
}

// RemotePaths is one dot-path or several. On the wire a single path is a
// string and several are an array, so the common case stays a plain string.
type RemotePaths []string

func (paths RemotePaths) MarshalJSON() ([]byte, error) {
	if len(paths) == 1 {
		return json.Marshal(paths[0])
	}
	return json.Marshal([]string(paths))
}

func (paths *RemotePaths) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*paths = nil
		if single != "" {
			*paths = RemotePaths{single}
		}
		return nil
	}
	var several []string
	if err := json.Unmarshal(data, &several); err != nil {
		return err
	}
	*paths = several
	return nil
}

// RemoteEntity resolves the declaration for a remote entity: the one with
// that key, else the RemoteEntityKeyAny one.
func (manifest ConnectorManifest) RemoteEntity(key string) (RemoteEntityDeclaration, bool) {
	var fallback *RemoteEntityDeclaration
	for index, declaration := range manifest.RemoteEntities {
		if declaration.Key == key {
			return declaration, true
		}
		if declaration.Key == RemoteEntityKeyAny {
			fallback = &manifest.RemoteEntities[index]
		}
	}
	if fallback != nil && key != "" {
		return *fallback, true
	}
	return RemoteEntityDeclaration{}, false
}
