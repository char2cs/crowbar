package play_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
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
			r := testkit.Start(t, tc.source)
			r.Begin()
			messages := r.Turn("go")
			require.Equal(t, tc.wantTrace, testkit.PlayedItems(messages))
			require.Equal(t, tc.wantDeltas, testkit.DeltasOf(messages))
			require.Equal(t, tc.wantPauses, r.Pauses.Recorded())
		})
	}
}

func TestPlayTextKeepsItsIdentityAndPhase(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: done, message_id: msg-1, phase: commentary}]\n")
	r.Begin()
	messages := r.Turn("go")
	recorded := testkit.Items(messages, "item/completed", "agentMessage")
	require.Equal(t, "msg-1", recorded[0]["id"])
	require.Equal(t, "commentary", recorded[0]["phase"])
	require.Equal(t, "done", recorded[0]["text"])
	shape.RequireShape(t, "agentMessage", recorded[0], shape.FixtureParams(t, "item_completed.agentMessage-schema.json")["item"])
}

func TestPlayTextSplitsOnCharactersNotBytes(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: 'héllo wörld', chunk: 2}]\n")
	r.Begin()
	require.Equal(t, []string{"hé", "ll", "o ", "wö", "rl", "d"}, testkit.DeltasOf(r.Turn("go")))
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
			r := testkit.Start(t, tc.source)
			r.Begin()
			messages := r.Turn("go")
			require.Equal(t, tc.wantTrace, testkit.PlayedItems(messages))
		})
	}
}
