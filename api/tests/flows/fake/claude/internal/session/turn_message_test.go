package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func (h *harness) requireScreen(
	wants []string,
) {
	h.t.Helper()
	for _, want := range wants {
		require.Contains(h.t, h.out.String(), want)
	}
}

func deltasOf(
	h *harness,
) (
	deltas []string,
) {
	for _, body := range h.named("MessageDisplay") {
		delta, _ := body["delta"].(string)
		deltas = append(deltas, delta)
	}
	return deltas
}

func finalsOf(
	h *harness,
) (
	finals []bool,
) {
	for _, body := range h.named("MessageDisplay") {
		final, _ := body["final"].(bool)
		finals = append(finals, final)
	}
	return finals
}

func TestTurnMessageSteps(t *testing.T) {
	tests := []struct {
		name       string
		steps      string
		stdin      string
		wantDeltas []string
		wantScreen []string
		wantReply  string
	}{
		{
			name:       "streamed in chunks",
			steps:      "steps:\n  - {do: text, text: hello world, chunk: 4}\n",
			wantDeltas: []string{"hell", "o wo", "rld"},
			wantReply:  "hello world",
		},
		{
			name:       "not streamed",
			steps:      "steps:\n  - {do: text, text: hello world, stream: false}\n",
			wantDeltas: []string{"hello world"},
			wantReply:  "hello world",
		},
		{
			name:       "echo prefixes the prompt",
			steps:      "steps:\n  - {do: echo, prefix: 'you said: '}\n",
			wantDeltas: []string{"you said: ask"},
			wantReply:  "you said: ask",
		},
		{
			name:       "subagent text stays off the wire",
			steps:      "steps:\n  - {do: text, text: main}\n  - do: subagent\n    steps:\n      - {do: text, text: inside}\n",
			wantDeltas: []string{"main"},
			wantReply:  "main",
		},
		{
			name:       "reasoning, diff and plan are drawn only",
			steps:      "steps:\n  - {do: reason, text: thinking}\n  - {do: diff, text: '+a'}\n  - {do: plan, message: Plan, steps: [{text: one}]}\n",
			wantScreen: []string{"thinking", "+a", "Plan", "- one"},
		},
		{
			name:       "screen waits for a line then clears",
			steps:      "steps:\n  - {do: screen, text: modal, wait: true, after: closed}\n",
			stdin:      "enter\n",
			wantScreen: []string{"modal", "\x1b[2J\x1b[3J\x1b[H", "closed"},
		},
		{
			name:       "screen without wait",
			steps:      "steps:\n  - {do: screen, text: banner}\n",
			wantScreen: []string{"banner"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, tc.stdin)
			require.NoError(t, h.session.Prompt(context.Background(), "ask"))
			require.Equal(t, tc.wantDeltas, deltasOf(h))
			h.requireScreen(tc.wantScreen)
			require.Equal(t, tc.wantReply, h.named("Stop")[0]["last_assistant_message"])
		})
	}
}

func assertChunk(
	t *testing.T,
	body map[string]any,
	index int,
) {
	t.Helper()
	require.Equal(t, index, number(t, body["index"]))
	require.Equal(t, index == 2, body["final"])
	require.Equal(t, "m1", body["message_id"])
}

func TestTurnTextLiveOnlyNeverClosesTheMessage(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: text, text: hello world, chunk: 4, complete: false}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	require.Equal(t, []string{"hell", "o wo", "rld"}, deltasOf(h))
	require.Equal(t, []bool{false, false, false}, finalsOf(h))
	require.Equal(t, "hello world", h.named("Stop")[0]["last_assistant_message"])
}

func TestTurnTextNumbersChunksAndMarksTheLast(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: text, text: abcdef, chunk: 2, every_ms: 7, message_id: m1}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	bodies := h.named("MessageDisplay")
	require.Len(t, bodies, 3)
	for index, body := range bodies {
		assertChunk(t, body, index)
	}
	require.Equal(t, []int{7, 7, 7}, h.sleeper.Slept)
}

func TestChunked(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		width int
		want  []string
	}{
		{name: "empty", text: "", width: 3, want: []string{""}},
		{name: "exact", text: "abcd", width: 2, want: []string{"ab", "cd"}},
		{name: "remainder", text: "abcde", width: 2, want: []string{"ab", "cd", "e"}},
		{name: "multibyte", text: "ééé", width: 2, want: []string{"éé", "é"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, chunked(tc.text, tc.width))
		})
	}
}

func TestOrDefault(t *testing.T) {
	tests := []struct {
		name  string
		value int
		want  int
	}{
		{name: "given", value: 5, want: 5},
		{name: "zero", value: 0, want: 9},
		{name: "negative", value: -1, want: 9},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, orDefault(tc.value, 9))
		})
	}
}
