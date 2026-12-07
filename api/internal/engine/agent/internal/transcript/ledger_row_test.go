package transcript_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestCheck_RefusesMalformedRows(t *testing.T) {
	message, err := transcript.NewRow(transcript.KindUserMessage, "T1", "",
		transcript.UserMessage{RequestID: "r1", Text: "a", Origin: transcript.OriginCrowbar})
	require.NoError(t, err)
	started, err := transcript.NewRow(transcript.KindTurnStarted, "T1", "", transcript.TurnStarted{RequestID: "r1"})
	require.NoError(t, err)
	settled, err := transcript.NewRow(transcript.KindPromptSettled, "", "", transcript.PromptSettled{RequestID: "r1"})
	require.NoError(t, err)

	without := func(
		r transcript.Row,
		edit func(*transcript.Row),
	) transcript.Row {
		edit(&r)
		return r
	}
	cases := []struct {
		name string
		row  transcript.Row
		ok   bool
	}{
		{"a well-formed user_message", message, true},
		{"a well-formed turn_started", started, true},
		{"a chat-level prompt_settled", settled, true},
		{"an unknown kind", without(message, func(r *transcript.Row) { r.Kind = "assistant_shout" }), false},
		{"a user_message without a turn", without(message, func(r *transcript.Row) { r.TurnID = "" }), false},
		{"a turn_started without a turn", without(started, func(r *transcript.Row) { r.TurnID = "" }), false},
		{"an undecodable user_message", without(message, func(r *transcript.Row) { r.Body = json.RawMessage("{") }), false},
		{"an undecodable prompt_settled", without(settled, func(r *transcript.Row) { r.Body = json.RawMessage("{") }), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := transcript.Check(transcript.State{}, tc.row)
			assert.Equal(t, tc.ok, err == nil)
		})
	}
}

func TestDecodeBody_RoundTripsWhatNewRowEncoded(t *testing.T) {
	row, err := transcript.NewRow(transcript.KindPromptSettled, "", "",
		transcript.PromptSettled{RequestID: "r1", Consumed: true, Reason: transcript.ReasonProviderBuiltin})
	require.NoError(t, err)

	got, err := transcript.DecodeBody[transcript.PromptSettled](row)
	require.NoError(t, err)
	assert.Equal(t, transcript.PromptSettled{RequestID: "r1", Consumed: true, Reason: "provider_builtin"}, got)

	_, err = transcript.DecodeBody[transcript.PromptSettled](transcript.Row{Body: json.RawMessage("[")})
	assert.Error(t, err)
}

func TestNewRow_RefusesABodyThatCannotBeEncoded(t *testing.T) {
	_, err := transcript.NewRow(transcript.KindUserMessage, "T1", "", make(chan int))
	assert.Error(t, err)
}
