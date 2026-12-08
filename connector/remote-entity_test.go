package connectormodel

import (
	"encoding/json"
	"testing"
)

func TestRemotePathsWireShape(t *testing.T) {
	cases := []struct {
		name  string
		wire  string
		paths RemotePaths
	}{
		{"one path is a string", `{"key":"a","id_path":"id","deleted_version_path":"deletedDate","operations":{}}`, RemotePaths{"deletedDate"}},
		{"several paths are an array", `{"key":"a","id_path":"id","deleted_version_path":["ChangeEventHeader.commitTimestamp","deletedDate"],"operations":{}}`, RemotePaths{"ChangeEventHeader.commitTimestamp", "deletedDate"}},
		{"no path is omitted", `{"key":"a","id_path":"id","operations":{}}`, nil},
	}
	for _, testCase := range cases {
		var declaration RemoteEntityDeclaration
		if err := json.Unmarshal([]byte(testCase.wire), &declaration); err != nil {
			t.Fatalf("%s: unmarshal: %v", testCase.name, err)
		}
		if len(declaration.DeletedVersionPath) != len(testCase.paths) {
			t.Fatalf("%s: got paths %v, want %v", testCase.name, declaration.DeletedVersionPath, testCase.paths)
		}
		for index, path := range testCase.paths {
			if declaration.DeletedVersionPath[index] != path {
				t.Fatalf("%s: got paths %v, want %v", testCase.name, declaration.DeletedVersionPath, testCase.paths)
			}
		}
		encoded, err := json.Marshal(declaration)
		if err != nil {
			t.Fatalf("%s: marshal: %v", testCase.name, err)
		}
		if string(encoded) != testCase.wire {
			t.Fatalf("%s: round trip gave %s, want %s", testCase.name, encoded, testCase.wire)
		}
	}
}

func TestRemoteEntityPrefersItsOwnDeclaration(t *testing.T) {
	manifest := ConnectorManifest{RemoteEntities: []RemoteEntityDeclaration{
		// The wildcard comes first on purpose: order must not decide.
		{Key: RemoteEntityKeyAny, IdPath: "Id"},
		{Key: "Account", IdPath: "AccountId"},
	}}

	own, found := manifest.RemoteEntity("Account")
	if !found || own.IdPath != "AccountId" {
		t.Fatalf("expected Account's own declaration, got %+v (found=%v)", own, found)
	}
	fallback, found := manifest.RemoteEntity("Invoice__c")
	if !found || fallback.Key != RemoteEntityKeyAny {
		t.Fatalf("expected the wildcard declaration for an undeclared entity, got %+v (found=%v)", fallback, found)
	}
	if _, found := manifest.RemoteEntity(""); found {
		t.Fatal("an event without a remote entity must not resolve to the wildcard")
	}
}

func TestRemoteEntityWithoutWildcardIsUnknown(t *testing.T) {
	manifest := ConnectorManifest{RemoteEntities: []RemoteEntityDeclaration{{Key: "contacts", IdPath: "id"}}}
	if _, found := manifest.RemoteEntity("deals"); found {
		t.Fatal("an undeclared entity resolved without a wildcard declaration")
	}
}
