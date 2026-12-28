package conversationmodel

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// The API always writes params, so a channel action has to decode with them.
func TestChannelActionDecodesItsParamsByActionType(t *testing.T) {
	var invitation ChannelAction
	require.NoError(t, json.Unmarshal([]byte(`{"id":"a1","action_type":"invitation","status":"accepted","params":{"note":"Hi Ana"},"metadata":{"usage":3}}`), &invitation))
	require.Equal(t, "a1", invitation.Id)
	require.Equal(t, ChannelActionStatusAccepted, invitation.Status)
	require.Equal(t, InvitationParams{Note: "Hi Ana"}, invitation.Params)
	require.EqualValues(t, 3, invitation.Metadata["usage"])

	var visit ChannelAction
	require.NoError(t, json.Unmarshal([]byte(`{"id":"a2","action_type":"profile_visit","params":{}}`), &visit))
	require.Equal(t, ProfileVisitParams{}, visit.Params)

	var inmail ChannelAction
	require.NoError(t, json.Unmarshal([]byte(`{"id":"a3","action_type":"inmail","params":{"subject":"Quick question"}}`), &inmail))
	require.IsType(t, InmailParams{}, inmail.Params)
}

func TestChannelActionWithoutOrWithUnknownParamsStillDecodes(t *testing.T) {
	for _, raw := range []string{
		`{"id":"a1","action_type":"invitation"}`,
		`{"id":"a1","action_type":"invitation","params":null}`,
		`{"id":"a1","action_type":"endorsement","params":{"skill":"Go"}}`,
	} {
		var action ChannelAction
		require.NoError(t, json.Unmarshal([]byte(raw), &action), raw)
		require.Equal(t, "a1", action.Id, raw)
		require.Nil(t, action.Params, raw)
	}
}

func TestChannelActionSurvivesARoundTrip(t *testing.T) {
	original := ChannelAction{Id: "a1", ActionType: ChannelActionTypeInvitation, Status: ChannelActionStatusPending,
		Params: InvitationParams{Note: "Hi", Email: "ana@example.com"}}
	encoded, err := json.Marshal(original)
	require.NoError(t, err)
	var decoded ChannelAction
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	require.Equal(t, original.Params, decoded.Params)
	require.Equal(t, original.Id, decoded.Id)

	var list []ChannelAction
	require.NoError(t, json.Unmarshal([]byte(`[`+string(encoded)+`]`), &list))
	require.Equal(t, original.Params, list[0].Params)
}
