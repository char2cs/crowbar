package turn_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func texts(
	events []map[string]any,
	kind string,
) (
	found []string,
) {
	for _, event := range events {
		if event["type"] == kind {
			found = append(found, testkit.Text(testkit.PayloadOf(event)["text"]))
		}
	}
	return found
}

func TestSpeechStepsBecomeWireEvents(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		prompt     string
		wantKinds  []string
		wantDeltas []string
		wantReason []string
		wantInter  []string
		wantFinal  string
		wantDelays []time.Duration
	}{
		{
			name:       "chunked text pauses between chunks",
			source:     "steps:\n  - do: text\n    text: abcdef\n    chunk: 2\n    every_ms: 10\n",
			wantKinds:  []string{"message.start", "agent.step", "message.delta", "message.delta", "message.delta", "message.complete"},
			wantDeltas: []string{"ab", "cd", "ef"},
			wantFinal:  "abcdef",
			wantDelays: []time.Duration{10 * time.Millisecond, 10 * time.Millisecond},
		},
		{
			name:       "echo repeats the prompt behind its prefix",
			source:     "steps:\n  - do: echo\n    prefix: 'you said: '\n",
			prompt:     "hi",
			wantKinds:  []string{"message.start", "agent.step", "message.delta", "message.complete"},
			wantDeltas: []string{"you said: hi"},
			wantFinal:  "you said: hi",
		},
		{
			name:       "reasoning shares the model call of the text that follows",
			source:     "steps:\n  - do: reason\n    text: thinking\n  - do: text\n    text: done\n",
			wantKinds:  []string{"message.start", "agent.step", "reasoning.delta", "message.delta", "message.complete"},
			wantDeltas: []string{"done"},
			wantReason: []string{"thinking"},
			wantFinal:  "done",
		},
		{
			name:      "text without streaming arrives whole as interim",
			source:    "steps:\n  - do: text\n    text: whole\n    stream: false\n",
			wantKinds: []string{"message.start", "agent.step", "message.interim", "message.complete"},
			wantInter: []string{"whole"},
			wantFinal: "whole",
		},
		{
			name:       "text without completion leaves no reply",
			source:     "steps:\n  - do: text\n    text: live\n    complete: false\n",
			wantKinds:  []string{"message.start", "agent.step", "message.delta", "message.complete"},
			wantDeltas: []string{"live"},
		},
		{
			name:       "sleep pauses the turn",
			source:     "steps:\n  - do: sleep\n    ms: 250\n",
			wantKinds:  []string{"message.start", "message.complete"},
			wantDelays: []time.Duration{250 * time.Millisecond},
		},
		{
			name:      "garbage and post become frames of the named type",
			source:    "steps:\n  - do: garbage\n    event: message.bogus\n    raw: '}{'\n  - do: post\n    event: notice\n    body: {message: heads up}\n",
			wantKinds: []string{"message.start", "message.bogus", "notice", "message.complete"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, events := testkit.RunScript(t, tc.source, tc.prompt)

			require.Equal(t, tc.wantKinds, testkit.Kinds(events))
			require.Equal(t, tc.wantDeltas, texts(events, "message.delta"))
			require.Equal(t, tc.wantReason, texts(events, "reasoning.delta"))
			require.Equal(t, tc.wantInter, texts(events, "message.interim"))
			require.Equal(t, tc.wantFinal, testkit.PayloadOf(events[len(events)-1])["text"])
			require.Equal(t, tc.wantDelays, r.Slept())
		})
	}
}
