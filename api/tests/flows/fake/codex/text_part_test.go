package codex_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"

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
			r := testkit.Start(t, "steps: [{do: text, text: ok, stream: false}]\n")
			r.Begin()
			r.Call("turn/start", map[string]any{"threadId": r.Thread, "input": tc.input})
			messages := r.Collect()
			require.Equal(t, tc.wantPrompt, userPrompt(messages))
		})
	}
}

func userPrompt(
	messages []testkit.Message,
) any {
	users := testkit.Items(messages, "item/started", "userMessage")
	if len(users) == 0 {
		return nil
	}
	return shape.At(users[0], "content", 0, "text")
}
