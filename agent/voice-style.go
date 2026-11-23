package agentmodel

import (
	"encoding/json"
	"fmt"

	"golang.org/x/exp/slices"
)

// VoiceStyle says when the voice of an agent speaks in a voice session. It is
// configuration on the Agent and read when voice is entered or handed over to a
// session of the agent, so a change applies to the next voice session.
type VoiceStyle string

const (
	// VoiceStyleConversational answers everything the person says: a one-to-one
	// conversation.
	VoiceStyleConversational VoiceStyle = "conversational"
	// VoiceStyleListener sits in on people who talk to each other and speaks only
	// when addressed by the agent's name.
	VoiceStyleListener VoiceStyle = "listener"
	// VoiceStyleModerator listens like VoiceStyleListener and also speaks when the
	// conversation has gone quiet: the page tells the voice model so.
	VoiceStyleModerator VoiceStyle = "moderator"
)

// DefaultVoiceStyle is the voice style of an agent that names none, and of
// every agent created before voice styles existed.
const DefaultVoiceStyle = VoiceStyleConversational

var VoiceStyles = []VoiceStyle{VoiceStyleConversational, VoiceStyleListener, VoiceStyleModerator}

func (VoiceStyle) Enum() []interface{} {
	enums := []interface{}{}
	for _, element := range VoiceStyles {
		enums = append(enums, element)
	}
	return enums
}

// UnmarshalJSON accepts a known voice style, and null or "" for "not given".
func (voiceStyle *VoiceStyle) UnmarshalJSON(byteArray []byte) error {
	if string(byteArray) == "null" {
		*voiceStyle = ""
		return nil
	}

	type _VoiceStyle VoiceStyle
	value := (*_VoiceStyle)(voiceStyle)
	if err := json.Unmarshal(byteArray, value); err != nil {
		return err
	}

	if *voiceStyle == "" || slices.Contains(VoiceStyles, *voiceStyle) {
		return nil
	}

	return fmt.Errorf("invalid voice style: %s", *voiceStyle)
}
