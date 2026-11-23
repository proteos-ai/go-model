package agentmodel

import (
	"encoding/json"
	"strings"
	"testing"
)

// What a session's voice assistant was told for this session alone is not for
// whoever can read the session: the wire object never holds it.
func TestSession_VoiceInstructionsAreNotOnTheWire(t *testing.T) {
	session := Session{Id: "s1", VoiceInstructions: "Speak slowly.", IsVoiceRecorded: true}

	wire, err := json.Marshal(session)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(wire), "instructions") || strings.Contains(string(wire), "Speak slowly") {
		t.Errorf("session JSON holds voice instructions: %s", wire)
	}
	if !strings.Contains(string(wire), `"is_voice_recorded":true`) {
		t.Errorf("session JSON lacks is_voice_recorded: %s", wire)
	}

	// Nor does a session take them from JSON: they are set at create only.
	read := Session{}
	if err := json.Unmarshal([]byte(`{"id":"s1","voice_instructions":"y"}`), &read); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if read.VoiceInstructions != "" {
		t.Errorf("session read from JSON = %+v, want no voice instructions", read)
	}
}
