package metamodel

// EnumValue represents a single allowed value in an enum
type EnumValue struct {
	Value       string `json:"value"`                 // The actual value stored
	Label       string `json:"label,omitempty"`       // Display label (defaults to Value if empty)
	Description string `json:"description,omitempty"` // Optional description/help text
	Icon        string `json:"icon,omitempty"`        // Optional Lucide icon name (PascalCase, e.g. "CircleCheck")
	Color       string `json:"color,omitempty"`       // Optional tint as #rrggbb; UI derives border/background from it
	// ParentValues lists the values of the attribute named by
	// EnumAttributeMeta.DependsOn under which this value is offered ("true" /
	// "false" for a boolean parent). Empty = offered whatever the parent holds.
	ParentValues []string `json:"parent_values,omitempty"`
}

// EnumAttributeMeta holds enum-specific options with inline values
type EnumAttributeMeta struct {
	Values []EnumValue `json:"values"`
	// DependsOn names a top-level sibling enum or boolean attribute whose value
	// decides which Values are offered (Category → Subcategory). Empty = no
	// dependency.
	DependsOn string `json:"depends_on,omitempty"`
}

// AllowsParentValue reports whether this value is offered while the parent
// attribute holds parent ("" = the parent is empty, where only the values
// without ParentValues are offered).
func (value EnumValue) AllowsParentValue(parent string) bool {
	if len(value.ParentValues) == 0 {
		return true
	}
	for _, allowed := range value.ParentValues {
		if allowed == parent {
			return true
		}
	}
	return false
}

// EnumMetaOf returns the enum meta of an enum attribute, or of an array
// attribute's enum items (a multi-select), in whatever shape the meta arrived.
// nil for every other attribute.
func EnumMetaOf(attribute Attribute) *EnumAttributeMeta {
	switch attribute.Type {
	case AttributeTypeEnum:
		return ParseMetaAs[EnumAttributeMeta](attribute.Meta)
	case AttributeTypeArray:
		arrayMeta := ParseMetaAs[ArrayAttributeMeta](attribute.Meta)
		if arrayMeta != nil && arrayMeta.Items != nil && arrayMeta.Items.Type == AttributeTypeEnum {
			return ParseMetaAs[EnumAttributeMeta](arrayMeta.Items.Meta)
		}
	}
	return nil
}
