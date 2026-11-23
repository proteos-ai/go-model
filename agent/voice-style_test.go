package agentmodel

import (
	"encoding/json"
	"testing"
)

func TestVoiceStyleUnmarshalJSON(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    VoiceStyle
		wantErr bool
	}{
		{name: "conversational", input: `"conversational"`, want: VoiceStyleConversational},
		{name: "listener", input: `"listener"`, want: VoiceStyleListener},
		{name: "moderator", input: `"moderator"`, want: VoiceStyleModerator},
		{name: "empty means not given", input: `""`, want: ""},
		{name: "null means not given", input: `null`, want: ""},
		{name: "unknown value", input: `"interviewer"`, wantErr: true},
		{name: "wrong type", input: `true`, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Start from a set value: "not given" must clear it, not leave it behind.
			voiceStyle := VoiceStyleListener
			err := json.Unmarshal([]byte(testCase.input), &voiceStyle)
			if testCase.wantErr {
				if err == nil {
					t.Fatalf("Unmarshal(%s) = %q, want an error", testCase.input, voiceStyle)
				}
				return
			}
			if err != nil {
				t.Fatalf("Unmarshal(%s): %v", testCase.input, err)
			}
			if voiceStyle != testCase.want {
				t.Errorf("Unmarshal(%s) = %q, want %q", testCase.input, voiceStyle, testCase.want)
			}
		})
	}
}
