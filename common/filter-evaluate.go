package common

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// EvaluateFilterGroup reports whether a record satisfies a predicate tree, in
// memory — the Go twin of the web client's evaluateFilterGroup and of the
// WHERE clause data-service compiles from the same tree. It exists for callers
// that hold the record already and must decide without a query (the record
// event trigger deciding whether an event starts a workflow).
//
// record is a flat record as decoded from JSON: platform columns and
// attributes side by side, nested objects as map[string]any, lists as []any.
//
// An empty group (no element, no nested group) holds. A field is a dot path
// into the record (`address.city`); a path that does not resolve is an empty
// value. A relation hop (`company_id.name`) therefore never resolves: the
// record holds the relation's id, not the related record.
//
// No entity schema is consulted, so a value's type is read off its shape:
//   - an object with a string `id` ({type, id} users and principals, {id, name}
//     files) compares on that id
//   - an object with an `amount` (currency) compares on the amount
//   - eq / ne and the order operators compare as numbers when both sides are
//     numbers, as instants when both sides are dates or timestamps, else as text
//   - contains / starts_with / ends_with ignore case, like the ILIKE they
//     compile to
//   - a list is tested by set membership (contains, not_contains, in, not_in,
//     contains_all), its items keyed like scalar values; every other operator
//     but empty / not_empty fails on a list
//   - in / not_in / contains_all take a pipe-joined value
//
// Two deliberate choices where the other implementations disagree: the
// negated operators (ne, not_in, not_contains) HOLD on an empty value, as in
// the web client — SQL's NULL comparison would drop the row — and the
// CurrentUser token never matches, because no viewer exists here.
//
// Pure.
func EvaluateFilterGroup(group FilterGroup, record map[string]any) bool {
	if len(group.Elements) == 0 && len(group.Groups) == 0 {
		return true
	}
	isOr := group.LogicalOperator == LogicalOperatorOr
	for _, element := range group.Elements {
		if evaluateFilterElement(element, record) == isOr {
			return isOr
		}
	}
	for _, nested := range group.Groups {
		if EvaluateFilterGroup(nested, record) == isOr {
			return isOr
		}
	}
	return !isOr
}

// PruneFilterGroup drops what the record-filter editor leaves behind while a
// filter is being authored — elements with no field (its pending row) and
// groups left empty — and defaults an absent joiner to and. It returns nil
// when no condition remains at any depth: an empty tree means "no filter".
// Pure.
func PruneFilterGroup(group FilterGroup) *FilterGroup {
	pruned := FilterGroup{LogicalOperator: group.LogicalOperator}
	if pruned.LogicalOperator == "" {
		pruned.LogicalOperator = LogicalOperatorAnd
	}
	for _, element := range group.Elements {
		if element.Field == "" {
			continue
		}
		pruned.Elements = append(pruned.Elements, element)
	}
	for _, nested := range group.Groups {
		if prunedNested := PruneFilterGroup(nested); prunedNested != nil {
			pruned.Groups = append(pruned.Groups, *prunedNested)
		}
	}
	if len(pruned.Elements) == 0 && len(pruned.Groups) == 0 {
		return nil
	}
	return &pruned
}

// unresolvedCurrentUser replaces the CurrentUser token in an operand. No
// stored value equals it, so eq / in fail and ne / not_in hold — never the
// empty string, which an empty owner would have matched.
const unresolvedCurrentUser = "\x00current_user:unresolved"

func evaluateFilterElement(element FilterElement, record map[string]any) bool {
	value := resolveFilterField(record, element.Field)

	switch element.Operator {
	case ComparisonOperatorEmpty:
		return isEmptyFilterValue(value)
	case ComparisonOperatorNotEmpty:
		return !isEmptyFilterValue(value)
	}

	operands := []string{element.Value}
	if element.Operator.IsMultiValue() {
		operands = strings.Split(element.Value, "|")
	}
	for index, operand := range operands {
		if IsCurrentUser(strings.TrimSpace(operand)) {
			operands[index] = unresolvedCurrentUser
		}
	}

	if items, isList := value.([]any); isList {
		return evaluateListElement(element.Operator, items, operands)
	}

	key, isComparable := filterComparisonKey(value)
	equalsAny := func() bool {
		if !isComparable {
			return false
		}
		for _, operand := range operands {
			if order, isOrdered := compareFilterValues(key, operand); isOrdered && order == 0 {
				return true
			}
		}
		return false
	}
	text := ""
	if isComparable {
		text = strings.ToLower(filterValueText(key))
	}
	operand := strings.ToLower(operands[0])

	switch element.Operator {
	case ComparisonOperatorEquals, ComparisonOperatorIn:
		return equalsAny()
	case ComparisonOperatorNotEquals, ComparisonOperatorNotIn:
		return !equalsAny()
	case ComparisonOperatorContains:
		return isComparable && strings.Contains(text, operand)
	case ComparisonOperatorNotContains:
		return !isComparable || !strings.Contains(text, operand)
	case ComparisonOperatorStartsWith:
		return isComparable && strings.HasPrefix(text, operand)
	case ComparisonOperatorEndsWith:
		return isComparable && strings.HasSuffix(text, operand)
	case ComparisonOperatorGreaterThan, ComparisonOperatorGreaterThanOrEqual,
		ComparisonOperatorLessThan, ComparisonOperatorLessThanOrEqual:
		if !isComparable {
			return false
		}
		order, isOrdered := compareFilterValues(key, operands[0])
		if !isOrdered {
			return false
		}
		switch element.Operator {
		case ComparisonOperatorGreaterThan:
			return order > 0
		case ComparisonOperatorGreaterThanOrEqual:
			return order >= 0
		case ComparisonOperatorLessThan:
			return order < 0
		default:
			return order <= 0
		}
	}
	// contains_all on a scalar, or an operator this build does not know.
	return false
}

// evaluateListElement applies the set-membership operators to a list value.
func evaluateListElement(operator ComparisonOperator, items []any, operands []string) bool {
	has := func(operand string) bool {
		for _, item := range items {
			key, isComparable := filterComparisonKey(item)
			if !isComparable {
				continue
			}
			if order, isOrdered := compareFilterValues(key, operand); isOrdered && order == 0 {
				return true
			}
		}
		return false
	}
	hasAny := func() bool {
		for _, operand := range operands {
			if has(operand) {
				return true
			}
		}
		return false
	}
	switch operator {
	case ComparisonOperatorContains, ComparisonOperatorIn:
		return hasAny()
	case ComparisonOperatorNotContains, ComparisonOperatorNotIn:
		return !hasAny()
	case ComparisonOperatorContainsAll:
		for _, operand := range operands {
			if !has(operand) {
				return false
			}
		}
		return true
	}
	return false
}

// resolveFilterField walks a dot path into the record. A missing segment, or
// a segment below something that is not an object, resolves to nil.
func resolveFilterField(record map[string]any, field string) any {
	var current any = record
	for _, segment := range strings.Split(field, ".") {
		object, isObject := current.(map[string]any)
		if !isObject {
			return nil
		}
		current = object[segment]
	}
	return current
}

// filterComparisonKey is the scalar a stored value is compared on: the value
// itself for a scalar, the id of an id-shaped object, the amount of a
// currency. isComparable is false for nil and for values with no such scalar
// (other objects, nested lists).
func filterComparisonKey(value any) (key any, isComparable bool) {
	switch typed := value.(type) {
	case nil:
		return nil, false
	case map[string]any:
		if id, isString := typed["id"].(string); isString {
			return id, true
		}
		if amount, hasAmount := typed["amount"]; hasAmount && amount != nil {
			if _, isNested := amount.(map[string]any); !isNested {
				return amount, true
			}
		}
		return nil, false
	case []any:
		return nil, false
	}
	return value, true
}

func isEmptyFilterValue(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return typed == ""
	case []any:
		return len(typed) == 0
	case map[string]any:
		return len(typed) == 0
	}
	return false
}

// compareFilterValues orders a stored scalar against an operand: as numbers
// when both are numbers, as instants when both are dates or timestamps, as
// booleans for a stored boolean, else as text. isOrdered is false when the
// two cannot be compared (a boolean against something that is not one).
func compareFilterValues(stored any, operand string) (order int, isOrdered bool) {
	if flag, isBool := stored.(bool); isBool {
		wanted, err := strconv.ParseBool(strings.TrimSpace(operand))
		if err != nil {
			return 0, false
		}
		switch {
		case flag == wanted:
			return 0, true
		case wanted:
			return -1, true
		default:
			return 1, true
		}
	}

	text := filterValueText(stored)
	if storedNumber, isNumber := parseFilterNumber(text); isNumber {
		if operandNumber, isNumber := parseFilterNumber(operand); isNumber {
			return compareOrdered(storedNumber, operandNumber), true
		}
	}
	if storedTime, isTime := parseFilterTime(text); isTime {
		if operandTime, isTime := parseFilterTime(operand); isTime {
			return storedTime.Compare(operandTime), true
		}
	}
	return strings.Compare(text, operand), true
}

// parseFilterNumber reads a finite decimal number. ParseFloat alone also
// accepts "inf", "nan" and hex floats, which are words and ids, not numbers.
func parseFilterNumber(text string) (float64, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || strings.ContainsAny(trimmed, "xXnNiIpP_") {
		return 0, false
	}
	number, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

func compareOrdered(left float64, right float64) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	}
	return 0
}

// filterTimeLayouts are the date and timestamp shapes records and filter
// values carry. A value without a zone is read as UTC, the zone data-service
// casts in.
var filterTimeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02",
}

func parseFilterTime(text string) (time.Time, bool) {
	trimmed := strings.TrimSpace(text)
	for _, layout := range filterTimeLayouts {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// filterValueText is a stored scalar as filter values are written: numbers
// without a trailing .0, booleans as true / false.
func filterValueText(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case bool:
		return strconv.FormatBool(typed)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(typed), 'f', -1, 32)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case json.Number:
		return typed.String()
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(encoded)
}
