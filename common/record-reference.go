package common

import (
	"strconv"
	"strings"
)

// RecordReferencePrefix opens a filter value that stands for a field of the
// record being edited: `$record.company` is "this record's company". A
// relation attribute's filter uses it to offer only the related records that
// fit the rest of the record (a deal's contact must belong to the deal's
// company). Like CurrentUser, the `$` keeps the token apart from data, so it
// is substituted on any field without consulting the attribute type.
const RecordReferencePrefix = "$record."

// RecordReferenceField returns the field a value references ("company" for
// "$record.company") and whether the value is a reference at all.
func RecordReferenceField(value string) (string, bool) {
	field, isReference := strings.CutPrefix(strings.TrimSpace(value), RecordReferencePrefix)
	if !isReference || field == "" {
		return "", false
	}
	return field, true
}

// RecordReferenceFields lists the record fields a filter's values reference,
// in tree order and without repeats. Set operators (in, not_in, contains_all)
// are read item by item.
func RecordReferenceFields(group FilterGroup) []string {
	var fields []string
	seen := map[string]bool{}
	walkFilterOperands(group, func(operand string) {
		if field, isReference := RecordReferenceField(operand); isReference && !seen[field] {
			seen[field] = true
			fields = append(fields, field)
		}
	})
	return fields
}

// ResolveRecordReferences returns a copy of group with every `$record.<field>`
// operand replaced by that field's value in record: the value itself for a
// scalar, the id of an id-shaped object, "true" / "false" for a boolean.
// missing lists, in tree order and without repeats, the referenced fields that
// are empty in record; when it is not empty the copy must not be used, since a
// filter comparing against nothing has no meaning the author intended.
//
// Pure.
func ResolveRecordReferences(group FilterGroup, record map[string]any) (resolved FilterGroup, missing []string) {
	seenMissing := map[string]bool{}
	substitute := func(operand string) string {
		field, isReference := RecordReferenceField(operand)
		if !isReference {
			return operand
		}
		text, isPresent := recordReferenceText(resolveFilterField(record, field))
		if !isPresent {
			if !seenMissing[field] {
				seenMissing[field] = true
				missing = append(missing, field)
			}
			return operand
		}
		return text
	}
	return mapFilterOperands(group, substitute), missing
}

// recordReferenceText is the text a referenced value is compared as.
func recordReferenceText(value any) (string, bool) {
	key, isComparable := filterComparisonKey(value)
	if !isComparable {
		return "", false
	}
	switch typed := key.(type) {
	case string:
		return typed, typed != ""
	case bool:
		return strconv.FormatBool(typed), true
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64), true
	case int:
		return strconv.Itoa(typed), true
	case int64:
		return strconv.FormatInt(typed, 10), true
	}
	return "", false
}

func walkFilterOperands(group FilterGroup, visit func(operand string)) {
	mapFilterOperands(group, func(operand string) string {
		visit(operand)
		return operand
	})
}

// mapFilterOperands copies group with each operand passed through transform;
// a set operator's pipe-joined value is transformed item by item.
func mapFilterOperands(group FilterGroup, transform func(operand string) string) FilterGroup {
	out := FilterGroup{LogicalOperator: group.LogicalOperator}
	for _, element := range group.Elements {
		if element.Operator.IsMultiValue() {
			items := strings.Split(element.Value, "|")
			for index, item := range items {
				items[index] = transform(item)
			}
			element.Value = strings.Join(items, "|")
		} else if !element.Operator.IsValueless() {
			element.Value = transform(element.Value)
		}
		out.Elements = append(out.Elements, element)
	}
	for _, nested := range group.Groups {
		out.Groups = append(out.Groups, mapFilterOperands(nested, transform))
	}
	return out
}
