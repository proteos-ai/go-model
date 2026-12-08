package common

import (
	"encoding/json"
	"testing"
)

// filterTestRecord is a deal as data-service publishes it: platform columns
// and attributes side by side, decoded from JSON.
func filterTestRecord(t *testing.T) map[string]any {
	t.Helper()
	const raw = `{
		"id": "rec_1",
		"created_at": "2026-12-07T10:30:00.123456Z",
		"created_by": {"type": "person", "id": "user_1"},
		"name": "Acme Inc",
		"stage": "won",
		"amount": 9,
		"score": 12.5,
		"is_vip": true,
		"is_archived": false,
		"notes": "",
		"tags": ["a", "b"],
		"no_tags": [],
		"owner": {"type": "person", "id": "user_2"},
		"watchers": [{"type": "person", "id": "user_2"}, {"type": "team", "id": "team_1"}],
		"budget": {"amount": 1500.5, "currency_code": "EUR"},
		"contract": {"id": "file_1", "name": "contract.pdf"},
		"address": {"city": "Berlin", "zip": "10115"},
		"company_id": "company_1",
		"close_date": "2026-12-31",
		"legacy_number": "42",
		"code": "007",
		"nickname": "Infinity"
	}`
	var record map[string]any
	if err := json.Unmarshal([]byte(raw), &record); err != nil {
		t.Fatalf("decode record: %v", err)
	}
	return record
}

func oneFilterElement(field string, operator ComparisonOperator, value string) FilterGroup {
	return FilterGroup{LogicalOperator: LogicalOperatorAnd, Elements: []FilterElement{{Field: field, Operator: operator, Value: value}}}
}

func TestEvaluateFilterGroupElements(t *testing.T) {
	record := filterTestRecord(t)
	cases := []struct {
		name     string
		field    string
		operator ComparisonOperator
		value    string
		want     bool
	}{
		// Text equality is exact; the text search operators ignore case.
		{"eq text", "stage", ComparisonOperatorEquals, "won", true},
		{"eq text other", "stage", ComparisonOperatorEquals, "lost", false},
		{"eq text is case-sensitive", "stage", ComparisonOperatorEquals, "Won", false},
		{"ne text", "stage", ComparisonOperatorNotEquals, "won", false},
		{"ne text other", "stage", ComparisonOperatorNotEquals, "lost", true},
		{"contains ignores case", "name", ComparisonOperatorContains, "ME i", true},
		{"contains miss", "name", ComparisonOperatorContains, "corp", false},
		{"not_contains", "name", ComparisonOperatorNotContains, "corp", true},
		{"not_contains hit", "name", ComparisonOperatorNotContains, "acme", false},
		{"starts_with ignores case", "name", ComparisonOperatorStartsWith, "ac", true},
		{"starts_with needs the prefix", "name", ComparisonOperatorStartsWith, "inc", false},
		{"ends_with ignores case", "name", ComparisonOperatorEndsWith, "INC", true},
		{"ends_with needs the suffix", "name", ComparisonOperatorEndsWith, "acme", false},

		// Numbers compare as numbers, on both sides of each boundary.
		{"eq number", "amount", ComparisonOperatorEquals, "9", true},
		{"eq number written 9.0", "amount", ComparisonOperatorEquals, "9.0", true},
		{"gt below", "amount", ComparisonOperatorGreaterThan, "8", true},
		{"gt at", "amount", ComparisonOperatorGreaterThan, "9", false},
		{"gt is numeric, not lexical", "amount", ComparisonOperatorGreaterThan, "10", false},
		{"gte at", "amount", ComparisonOperatorGreaterThanOrEqual, "9", true},
		{"gte above", "amount", ComparisonOperatorGreaterThanOrEqual, "9.5", false},
		{"lt above", "amount", ComparisonOperatorLessThan, "10", true},
		{"lt at", "amount", ComparisonOperatorLessThan, "9", false},
		{"lte at", "amount", ComparisonOperatorLessThanOrEqual, "9", true},
		{"lte below", "amount", ComparisonOperatorLessThanOrEqual, "8.9", false},
		{"fraction", "score", ComparisonOperatorGreaterThan, "12.4", true},
		{"legacy numeric string", "legacy_number", ComparisonOperatorGreaterThan, "5", true},
		{"in numbers", "amount", ComparisonOperatorIn, "1|9|20", true},
		{"not_in numbers", "amount", ComparisonOperatorNotIn, "1|9|20", false},

		// Booleans.
		{"eq true", "is_vip", ComparisonOperatorEquals, "true", true},
		{"eq false on true", "is_vip", ComparisonOperatorEquals, "false", false},
		{"eq false", "is_archived", ComparisonOperatorEquals, "false", true},
		{"ne true on false", "is_archived", ComparisonOperatorNotEquals, "true", true},
		{"boolean against text", "is_vip", ComparisonOperatorEquals, "yes", false},

		// Set operands are pipe-joined.
		{"in", "stage", ComparisonOperatorIn, "won|lost", true},
		{"in miss", "stage", ComparisonOperatorIn, "open|lost", false},
		{"not_in", "stage", ComparisonOperatorNotIn, "won|lost", false},
		{"not_in miss", "stage", ComparisonOperatorNotIn, "open|lost", true},

		// Presence.
		{"empty string", "notes", ComparisonOperatorEmpty, "", true},
		{"empty list", "no_tags", ComparisonOperatorEmpty, "", true},
		{"empty absent", "missing", ComparisonOperatorEmpty, "", true},
		{"empty on a value", "stage", ComparisonOperatorEmpty, "", false},
		{"empty on false", "is_archived", ComparisonOperatorEmpty, "", false},
		{"not_empty", "stage", ComparisonOperatorNotEmpty, "", true},
		{"not_empty absent", "missing", ComparisonOperatorNotEmpty, "", false},
		{"not_empty list", "tags", ComparisonOperatorNotEmpty, "", true},
		{"not_empty object", "owner", ComparisonOperatorNotEmpty, "", true},

		// An empty value fails the positive operators and passes the negated ones.
		{"eq on absent", "missing", ComparisonOperatorEquals, "x", false},
		{"ne on absent", "missing", ComparisonOperatorNotEquals, "x", true},
		{"in on absent", "missing", ComparisonOperatorIn, "x|y", false},
		{"not_in on absent", "missing", ComparisonOperatorNotIn, "x|y", true},
		{"contains on absent", "missing", ComparisonOperatorContains, "x", false},
		{"not_contains on absent", "missing", ComparisonOperatorNotContains, "x", true},
		{"gt on absent", "missing", ComparisonOperatorGreaterThan, "0", false},
		{"lt on absent", "missing", ComparisonOperatorLessThan, "0", false},

		// Object paths resolve; a relation hop does not (the record holds the id).
		{"object path", "address.city", ComparisonOperatorEquals, "Berlin", true},
		{"object path miss", "address.city", ComparisonOperatorEquals, "Paris", false},
		{"relation id", "company_id", ComparisonOperatorEquals, "company_1", true},
		{"relation hop", "company_id.name", ComparisonOperatorEquals, "Acme", false},
		{"relation hop is empty", "company_id.name", ComparisonOperatorEmpty, "", true},

		// Id-shaped objects compare on their id, currencies on their amount.
		{"user id", "owner", ComparisonOperatorEquals, "user_2", true},
		{"user id other", "owner", ComparisonOperatorEquals, "user_1", false},
		{"user in", "owner", ComparisonOperatorIn, "user_1|user_2", true},
		{"user ne", "owner", ComparisonOperatorNotEquals, "user_1", true},
		{"platform column", "created_by", ComparisonOperatorEquals, "user_1", true},
		{"file id", "contract", ComparisonOperatorEquals, "file_1", true},
		{"currency gt", "budget", ComparisonOperatorGreaterThan, "1500", true},
		{"currency gt at", "budget", ComparisonOperatorGreaterThan, "1500.5", false},
		{"currency eq", "budget", ComparisonOperatorEquals, "1500.50", true},
		{"object without a key", "address", ComparisonOperatorEquals, "Berlin", false},
		{"object without a key, negated", "address", ComparisonOperatorNotEquals, "Berlin", true},

		// Dates and timestamps compare as instants.
		{"timestamp after a date", "created_at", ComparisonOperatorGreaterThan, "2026-12-07", true},
		{"timestamp before the next day", "created_at", ComparisonOperatorLessThan, "2026-12-08", true},
		{"timestamp not after the next day", "created_at", ComparisonOperatorGreaterThan, "2026-12-08", false},
		{"timestamp is not the day's midnight", "created_at", ComparisonOperatorEquals, "2026-12-07", false},
		{"timestamp in another zone", "created_at", ComparisonOperatorLessThan, "2026-12-07T11:00:00+01:00", false},
		{"timestamp equal across zones", "created_at", ComparisonOperatorEquals, "2026-12-07T11:30:00.123456+01:00", true},
		{"date eq", "close_date", ComparisonOperatorEquals, "2026-12-31", true},
		{"date lte", "close_date", ComparisonOperatorLessThanOrEqual, "2026-12-31", true},
		{"date lt", "close_date", ComparisonOperatorLessThan, "2026-12-31", false},
		{"date across a year boundary", "close_date", ComparisonOperatorLessThan, "2027-01-01", true},

		// Lists are tested by membership.
		{"list contains", "tags", ComparisonOperatorContains, "a", true},
		{"list contains is whole-item", "tags", ComparisonOperatorContains, "ab", false},
		{"list not_contains", "tags", ComparisonOperatorNotContains, "c", true},
		{"list not_contains hit", "tags", ComparisonOperatorNotContains, "b", false},
		{"list in any", "tags", ComparisonOperatorIn, "c|b", true},
		{"list in none", "tags", ComparisonOperatorIn, "c|d", false},
		{"list not_in", "tags", ComparisonOperatorNotIn, "c|d", true},
		{"list not_in hit", "tags", ComparisonOperatorNotIn, "c|a", false},
		{"list contains_all", "tags", ComparisonOperatorContainsAll, "a|b", true},
		{"list contains_all missing one", "tags", ComparisonOperatorContainsAll, "a|c", false},
		{"empty list not_contains", "no_tags", ComparisonOperatorNotContains, "a", true},
		{"empty list not_in", "no_tags", ComparisonOperatorNotIn, "a|b", true},
		{"empty list contains", "no_tags", ComparisonOperatorContains, "a", false},
		{"list of id objects", "watchers", ComparisonOperatorContains, "team_1", true},
		{"list of id objects miss", "watchers", ComparisonOperatorContains, "team_2", false},
		{"scalar operator on a list", "tags", ComparisonOperatorEquals, "a", false},
		{"contains_all on a scalar", "stage", ComparisonOperatorContainsAll, "won", false},

		// The current-user token has no viewer to resolve to.
		{"current user eq", "owner", ComparisonOperatorEquals, CurrentUser, false},
		{"current user ne", "owner", ComparisonOperatorNotEquals, CurrentUser, true},
		{"current user in a set", "owner", ComparisonOperatorIn, CurrentUser + "|user_2", true},
		{"current user alone in a set", "owner", ComparisonOperatorIn, CurrentUser, false},
		{"current user on an empty owner", "missing", ComparisonOperatorEquals, CurrentUser, false},

		// Words that ParseFloat would read as numbers stay text.
		{"infinity is text", "nickname", ComparisonOperatorEquals, "inf", false},
		{"infinity equals itself", "nickname", ComparisonOperatorEquals, "Infinity", true},
		// A digit string compares as a number, as in the web client.
		{"zero-padded code compares numerically", "code", ComparisonOperatorEquals, "7", true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			group := oneFilterElement(testCase.field, testCase.operator, testCase.value)
			if got := EvaluateFilterGroup(group, record); got != testCase.want {
				t.Fatalf("%s %s %q: got %v, want %v", testCase.field, testCase.operator, testCase.value, got, testCase.want)
			}
		})
	}
}

func TestEvaluateFilterGroupJoinsElementsAndGroups(t *testing.T) {
	record := filterTestRecord(t)
	holds := FilterElement{Field: "stage", Operator: ComparisonOperatorEquals, Value: "won"}
	fails := FilterElement{Field: "stage", Operator: ComparisonOperatorEquals, Value: "lost"}

	cases := []struct {
		name  string
		group FilterGroup
		want  bool
	}{
		{"empty group holds", FilterGroup{LogicalOperator: LogicalOperatorAnd}, true},
		{"empty or-group holds", FilterGroup{LogicalOperator: LogicalOperatorOr}, true},
		{"and: all hold", FilterGroup{LogicalOperator: LogicalOperatorAnd, Elements: []FilterElement{holds, holds}}, true},
		{"and: one fails", FilterGroup{LogicalOperator: LogicalOperatorAnd, Elements: []FilterElement{holds, fails}}, false},
		{"or: one holds", FilterGroup{LogicalOperator: LogicalOperatorOr, Elements: []FilterElement{fails, holds}}, true},
		{"or: none holds", FilterGroup{LogicalOperator: LogicalOperatorOr, Elements: []FilterElement{fails, fails}}, false},
		{"absent joiner is and", FilterGroup{Elements: []FilterElement{holds, fails}}, false},
		{
			"and of an element and an or-group that holds",
			FilterGroup{LogicalOperator: LogicalOperatorAnd, Elements: []FilterElement{holds},
				Groups: []FilterGroup{{LogicalOperator: LogicalOperatorOr, Elements: []FilterElement{fails, holds}}}},
			true,
		},
		{
			"and of an element and an or-group that fails",
			FilterGroup{LogicalOperator: LogicalOperatorAnd, Elements: []FilterElement{holds},
				Groups: []FilterGroup{{LogicalOperator: LogicalOperatorOr, Elements: []FilterElement{fails, fails}}}},
			false,
		},
		{
			"or of a failing element and an and-group that holds",
			FilterGroup{LogicalOperator: LogicalOperatorOr, Elements: []FilterElement{fails},
				Groups: []FilterGroup{{LogicalOperator: LogicalOperatorAnd, Elements: []FilterElement{holds, holds}}}},
			true,
		},
		{
			"or of a failing element and an and-group that fails",
			FilterGroup{LogicalOperator: LogicalOperatorOr, Elements: []FilterElement{fails},
				Groups: []FilterGroup{{LogicalOperator: LogicalOperatorAnd, Elements: []FilterElement{holds, fails}}}},
			false,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := EvaluateFilterGroup(testCase.group, record); got != testCase.want {
				t.Fatalf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestEvaluateFilterGroupOnANilRecord(t *testing.T) {
	if EvaluateFilterGroup(oneFilterElement("stage", ComparisonOperatorEquals, "won"), nil) {
		t.Fatal("a nil record must not satisfy a condition")
	}
	if !EvaluateFilterGroup(oneFilterElement("stage", ComparisonOperatorEmpty, ""), nil) {
		t.Fatal("every field of a nil record is empty")
	}
}

func TestPruneFilterGroup(t *testing.T) {
	pending := FilterElement{Field: "", Operator: ComparisonOperatorEquals, Value: ""}
	real := FilterElement{Field: "stage", Operator: ComparisonOperatorEquals, Value: "won"}

	t.Run("nothing but editor residue is no filter", func(t *testing.T) {
		group := FilterGroup{LogicalOperator: LogicalOperatorAnd, Elements: []FilterElement{pending},
			Groups: []FilterGroup{{LogicalOperator: LogicalOperatorOr, Elements: []FilterElement{pending}}, {LogicalOperator: LogicalOperatorOr}}}
		if pruned := PruneFilterGroup(group); pruned != nil {
			t.Fatalf("expected nil, got %+v", pruned)
		}
	})

	t.Run("pending rows and empty groups are dropped, conditions kept", func(t *testing.T) {
		group := FilterGroup{Elements: []FilterElement{pending, real},
			Groups: []FilterGroup{
				{LogicalOperator: LogicalOperatorOr, Elements: []FilterElement{pending}},
				{LogicalOperator: LogicalOperatorOr, Elements: []FilterElement{real, pending}},
			}}
		pruned := PruneFilterGroup(group)
		if pruned == nil {
			t.Fatal("expected a filter")
		}
		if pruned.LogicalOperator != LogicalOperatorAnd {
			t.Fatalf("absent joiner should default to and, got %q", pruned.LogicalOperator)
		}
		if len(pruned.Elements) != 1 || pruned.Elements[0] != real {
			t.Fatalf("root elements: %+v", pruned.Elements)
		}
		if len(pruned.Groups) != 1 || pruned.Groups[0].LogicalOperator != LogicalOperatorOr ||
			len(pruned.Groups[0].Elements) != 1 || pruned.Groups[0].Elements[0] != real {
			t.Fatalf("nested groups: %+v", pruned.Groups)
		}
	})
}
