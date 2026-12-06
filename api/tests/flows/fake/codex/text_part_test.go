package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPromptComesFromTheFirstTextPart(t *testing.T) {
	tests := []struct {
		name       string
		input      []any
		wantPrompt any
	}{
		{
			name:       "first text part wins",
			input:      []any{map[string]any{"type": "image", "url": "x"}, map[string]any{"type": "text", "text": "one"}, map[string]any{"type": "text", "text": "two"}},
			wantPrompt: "one",
		},
		{name: "no text part", input: []any{map[string]any{"type": "image", "url": "x"}}},
		{name: "no input", input: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, "steps: [{do: text, text: ok, stream: false}]\n")
			r.begin()
			r.call("turn/start", map[string]any{"threadId": r.thread, "input": tc.input})
			messages := r.collect()
			require.Equal(t, tc.wantPrompt, userPrompt(messages))
		})
	}
}

func userPrompt(
	messages []message,
) any {
	users := items(messages, "item/started", "userMessage")
	if len(users) == 0 {
		return nil
	}
	return at(users[0], "content", 0, "text")
}
