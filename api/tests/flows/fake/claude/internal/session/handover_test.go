package session

import (
	"context"
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"
)

func (h *harness) stopReplies() (
	replies []any,
) {
	for _, body := range h.named("Stop") {
		replies = append(replies, body["last_assistant_message"])
	}
	return replies
}

func (h *harness) announced() (
	prompts []any,
) {
	for _, body := range h.named("UserPromptSubmit") {
		prompts = append(prompts, body["prompt"])
	}
	return prompts
}

func (h *harness) typeKeys(
	keys io.Writer,
	texts ...string,
) {
	h.t.Helper()
	for _, text := range texts {
		_, err := io.WriteString(keys, text)
		require.NoError(h.t, err)
	}
}

func (h *harness) takeUntilIdle(
	input *terminal.Input,
) {
	h.t.Helper()
	for input.Waiting() {
		next, open := input.Next(h.t.Context())
		require.True(h.t, open)
		require.NoError(h.t, h.session.Take(h.t.Context(), next))
	}
}

func (h *harness) overhear(
	line string,
) {
	h.session.Overhear(context.Background(), line)
}

func (h *harness) handOver(
	texts []string,
) {
	h.t.Helper()
	reader, writer := io.Pipe()
	h.t.Cleanup(func() { _ = writer.Close() })
	line := terminal.NewInputLine(terminal.NewScreen(testkit.AnsweringTerminal{Out: io.Discard, Keys: writer}), *h.session.config.Script.Composer)
	input := terminal.NewComposerInput(reader, line)
	h.session.config.Input, h.session.config.Line = input, line
	input.Listen(h.overhear)
	done := make(chan error, 1)
	go func() { done <- h.session.Take(context.Background(), "start") }()
	<-h.out.Held
	h.typeKeys(writer, keysOf(texts)...)
	require.NoError(h.t, <-done)
	h.takeUntilIdle(input)
}

func TestSessionRunsWhatItWasHandedDuringATurn(t *testing.T) {
	tests := []struct {
		name      string
		typed     []string
		announced []any
		replies   []any
	}{
		{
			name:      "together and without announcing it again",
			typed:     []string{"one", "two"},
			announced: []any{"start", "one", "two"},
			replies:   []any{"one\ntwo"},
		},
		{
			name:      "one by one and announced again after a command",
			typed:     []string{"one", "/cost", "two"},
			announced: []any{"start", "one", "two", "/cost", "two"},
			replies:   []any{"one", "/cost", "two"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, "composer: {announces_on: \"\"}\nsteps:\n  - {do: hang, on: start}\n  - {do: echo}\n", nil, "")

			h.handOver(tc.typed)

			require.Equal(t, tc.announced, h.announced())
			require.Equal(t, tc.replies, h.stopReplies())
		})
	}
}

func keysOf(
	texts []string,
) (
	keys []string,
) {
	for _, text := range texts {
		keys = append(keys, "\x1b[200~"+text+"\x1b[201~", "\r")
	}
	return append(keys, "\x1b")
}
