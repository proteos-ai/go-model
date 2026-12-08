package connectorapi

import (
	"encoding/json"
	"strings"
	"testing"

	"go.proteos.ai/model/common"
)

// executed_as is tri-state on an update. A client that changes something else
// must not send it at all: a null would clear it.
func TestUpdateConnectionRequestOmitsUnsetExecutedAs(t *testing.T) {
	name := "HubSpot EU"
	encoded, err := json.Marshal(UpdateConnectionRequest{DisplayName: &name})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "executed_as") {
		t.Fatalf("unset executed_as must be omitted: %s", encoded)
	}
	cleared, err := json.Marshal(UpdateConnectionRequest{ExecutedAs: common.Optional[common.UserRef]{Present: true}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cleared), `"executed_as":null`) {
		t.Fatalf("an explicit clear must encode as null: %s", cleared)
	}
	var decoded UpdateConnectionRequest
	if err := json.Unmarshal([]byte(`{"display_name":"x"}`), &decoded); err != nil || decoded.ExecutedAs.Present {
		t.Fatalf("an absent key must decode as not present: %+v %v", decoded.ExecutedAs, err)
	}
	if err := json.Unmarshal([]byte(`{"executed_as":{"type":"person","id":"user-1"}}`), &decoded); err != nil ||
		decoded.ExecutedAs.Value == nil || decoded.ExecutedAs.Value.Id != "user-1" {
		t.Fatalf("a user reference must decode as the value: %+v %v", decoded.ExecutedAs, err)
	}
}
