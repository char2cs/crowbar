package codex_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlayText(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantTrace  []string
		wantDeltas []string
		wantPauses []int
	}{
		{
			name:       "streams in chunks then records the whole text",
			source:     "steps: [{do: text, text: 'hello world', chunk: 5, every_ms: 7}]\n",
			wantTrace:  []string{"item/started:agentMessage", "item/agentMessage/delta", "item/agentMessage/delta", "item/agentMessage/delta", "item/completed:agentMessage"},
			wantDeltas: []string{"hello", " worl", "d"},
			wantPauses: []int{7, 7, 7},
		},
		{
			name:       "default chunk and pace",
			source:     "steps: [{do: text, text: short}]\n",
			wantTrace:  []string{"item/started:agentMessage", "item/agentMessage/delta", "item/completed:agentMessage"},
			wantDeltas: []string{"short"},
			wantPauses: []int{25},
		},
		{
			name:      "recorded without streaming",
			source:    "steps: [{do: text, text: whole, stream: false}]\n",
			wantTrace: []string{"item/started:agentMessage", "item/completed:agentMessage"},
		},
		{
			name:       "a live stream that is never recorded",
			source:     "steps: [{do: text, text: live, complete: false}]\n",
			wantTrace:  []string{"item/started:agentMessage", "item/agentMessage/delta"},
			wantDeltas: []string{"live"},
			wantPauses: []int{25},
		},
		{
			name:       "echoes the prompt behind a prefix",
			source:     "steps: [{do: echo, prefix: 'E:'}]\n",
			wantTrace:  []string{"item/started:agentMessage", "item/agentMessage/delta", "item/completed:agentMessage"},
			wantDeltas: []string{"E:go"},
			wantPauses: []int{25},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			require.Equal(t, tc.wantTrace, playedItems(messages))
			require.Equal(t, tc.wantDeltas, deltasOf(messages))
			require.Equal(t, tc.wantPauses, r.pauses.recorded())
		})
	}
}

func TestPlayTextKeepsItsIdentityAndPhase(t *testing.T) {
	r := start(t, "steps: [{do: text, text: done, message_id: msg-1, phase: commentary}]\n")
	r.begin()
	messages := r.turn("go")
	recorded := items(messages, "item/completed", "agentMessage")
	require.Equal(t, "msg-1", recorded[0]["id"])
	require.Equal(t, "commentary", recorded[0]["phase"])
	require.Equal(t, "done", recorded[0]["text"])
	requireShape(t, "agentMessage", recorded[0], fixtureParams(t, "item_completed.agentMessage-schema.json")["item"])
}

func TestPlayTextSplitsOnCharactersNotBytes(t *testing.T) {
	r := start(t, "steps: [{do: text, text: 'héllo wörld', chunk: 2}]\n")
	r.begin()
	require.Equal(t, []string{"hé", "ll", "o ", "wö", "rl", "d"}, deltasOf(r.turn("go")))
}

func TestPlayReason(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantTrace []string
	}{
		{
			name:      "summary part, deltas, then the closed item",
			source:    "steps: [{do: reason, text: think, chunk: 3}]\n",
			wantTrace: []string{"item/started:reasoning", "item/reasoning/summaryPartAdded", "item/reasoning/summaryTextDelta", "item/reasoning/summaryTextDelta", "item/completed:reasoning"},
		},
		{
			name:      "not streamed",
			source:    "steps: [{do: reason, text: think, stream: false}]\n",
			wantTrace: []string{"item/started:reasoning", "item/completed:reasoning"},
		},
		{
			name:      "never closed",
			source:    "steps: [{do: reason, text: think, chunk: 3, complete: false}]\n",
			wantTrace: []string{"item/started:reasoning", "item/reasoning/summaryPartAdded", "item/reasoning/summaryTextDelta", "item/reasoning/summaryTextDelta"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			require.Equal(t, tc.wantTrace, playedItems(messages))
		})
	}
}

func playedItems(
	messages []message,
) (
	played []string,
) {
	for _, entry := range trace(messages) {
		isItem := strings.HasPrefix(entry, "item/")
		isUser := strings.HasSuffix(entry, ":userMessage")
		if isItem && !isUser {
			played = append(played, entry)
		}
	}
	return played
}

func deltasOf(
	messages []message,
) (
	deltas []string,
) {
	for _, received := range messages {
		if received.Method == "item/agentMessage/delta" {
			deltas = append(deltas, text(received.Params["delta"]))
		}
	}
	return deltas
}
