package connectorapi

// RemoteEntityField is one field of a remote entity, as the connected system
// lists it on one connection. Key is the path an attribute mapping names as its
// remote_field ("properties.email"), so a listed field lines up with the
// mappings without translation.
type RemoteEntityField struct {
	Key   string `json:"key"`
	Label string `json:"label,omitempty"`
	// Type is the field's type in the connected system's own words.
	Type string `json:"type,omitempty"`
	// Options are the values a choice field takes, as the connected system
	// returns them.
	Options []any `json:"options,omitempty"`
}

// GetRemoteEntityFieldsResponse is every field of one remote entity. The list
// is not paged: an attribute mapping can name any of them.
type GetRemoteEntityFieldsResponse struct {
	Data []RemoteEntityField `json:"data"`
}
