package common

import (
	"reflect"
	"testing"
)

func TestResolveRecordReferences(t *testing.T) {
	record := map[string]any{
		"company":   "company_1",
		"owner":     map[string]any{"type": "person", "id": "user_2"},
		"is_active": false,
		"score":     float64(3),
		"region":    "",
	}
	filter := FilterGroup{
		LogicalOperator: LogicalOperatorAnd,
		Elements: []FilterElement{
			{Field: "company", Operator: ComparisonOperatorEquals, Value: "$record.company"},
			{Field: "owner", Operator: ComparisonOperatorIn, Value: "$record.owner|user_9|" + CurrentUser},
			{Field: "status", Operator: ComparisonOperatorNotEquals, Value: "archived"},
		},
		Groups: []FilterGroup{{
			LogicalOperator: LogicalOperatorOr,
			Elements: []FilterElement{
				{Field: "is_active", Operator: ComparisonOperatorEquals, Value: "$record.is_active"},
				{Field: "score", Operator: ComparisonOperatorGreaterThan, Value: "$record.score"},
				{Field: "email", Operator: ComparisonOperatorEmpty},
			},
		}},
	}

	resolved, missing := ResolveRecordReferences(filter, record)
	if len(missing) != 0 {
		t.Fatalf("missing = %v, want none", missing)
	}
	got := []string{
		resolved.Elements[0].Value, resolved.Elements[1].Value, resolved.Elements[2].Value,
		resolved.Groups[0].Elements[0].Value, resolved.Groups[0].Elements[1].Value,
	}
	want := []string{"company_1", "user_2|user_9|" + CurrentUser, "archived", "false", "3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("resolved values = %v, want %v", got, want)
	}
	if filter.Elements[0].Value != "$record.company" {
		t.Fatalf("the input filter was mutated: %q", filter.Elements[0].Value)
	}

	// An empty string, an absent field and an unresolvable object all count as
	// missing, each once, in tree order.
	gaps := FilterGroup{LogicalOperator: LogicalOperatorAnd, Elements: []FilterElement{
		{Field: "region", Operator: ComparisonOperatorEquals, Value: "$record.region"},
		{Field: "country", Operator: ComparisonOperatorIn, Value: "$record.country|$record.region"},
	}}
	if _, missing := ResolveRecordReferences(gaps, record); !reflect.DeepEqual(missing, []string{"region", "country"}) {
		t.Fatalf("missing = %v, want [region country]", missing)
	}
	if fields := RecordReferenceFields(gaps); !reflect.DeepEqual(fields, []string{"region", "country"}) {
		t.Fatalf("RecordReferenceFields = %v, want [region country]", fields)
	}
}
