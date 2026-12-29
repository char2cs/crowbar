package session

import (
	"context"
	"io"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"

	"github.com/stretchr/testify/require"
)

func TestTurnFlowSteps(t *testing.T) {
	tests := []struct {
		name       string
		steps      string
		wantEvents []string
		wantSleeps []int
		check      func(*testing.T, *harness)
	}{
		{
			name:       "sleep defaults and overrides",
			steps:      "steps:\n  - {do: sleep}\n  - {do: sleep, ms: 5}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "Stop"},
			wantSleeps: []int{1000, 5},
		},
		{
			name:       "repeat plays its steps the given number of times",
			steps:      "steps:\n  - do: repeat\n    times: 3\n    steps:\n      - {do: text, text: x, stream: false, every_ms: 1}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "MessageDisplay", "MessageDisplay", "MessageDisplay", "Stop"},
			wantSleeps: []int{1, 1, 1},
		},
		{
			name:       "repeat once by default",
			steps:      "steps:\n  - do: repeat\n    steps:\n      - {do: text, text: x, stream: false, every_ms: 1}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "MessageDisplay", "Stop"},
			wantSleeps: []int{1},
		},
		{
			name:       "stop ends the turn with its message",
			steps:      "steps:\n  - {do: stop, message: all done}\n  - {do: text, text: never}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "Stop"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.Equal(t, "all done", h.named("Stop")[0]["last_assistant_message"])
			},
		},
		{
			name:       "steps after stop play once the turn is closed",
			steps:      "steps:\n  - do: stop\n    message: all done\n    after:\n      - {do: ask, message: late, tool_name: Bash}\n  - {do: text, text: never}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "Stop", "PermissionRequest"},
		},
		{
			name:       "fail reports a stop failure and no stop",
			steps:      "steps:\n  - {do: fail, reason: Usage limit, kind: rate_limit, detail: resets at 18:00, message: partial}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "StopFailure"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				failure := h.named("StopFailure")[0]
				require.Equal(t, "rate_limit", failure["error"])
				require.Equal(t, "resets at 18:00", failure["error_details"])
				require.Equal(t, "partial", failure["last_assistant_message"])
			},
		},
		{
			name:       "fail without a kind names the reason",
			steps:      "steps:\n  - {do: fail, reason: The provider gave no reason.}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "StopFailure"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.Equal(t, "The provider gave no reason.", h.named("StopFailure")[0]["error"])
			},
		},
		{
			name:       "lose-session makes a later resume refused",
			steps:      "steps:\n  - {do: lose-session}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "Stop"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.True(t, h.home.Refused("11111111-2222-4333-8444-555555555555"))
			},
		},
		{
			name:       "garbage goes out verbatim on the named route",
			steps:      "steps:\n  - {do: garbage, event: tool_post, raw: '{oops'}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "tool_post", "Stop"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.Equal(t, "{oops", h.all()[2].Body["raw"])
			},
		},
		{
			name:       "post carries the session and the given body",
			steps:      "steps:\n  - {do: post, event: telemetry, body: {used: 4}}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "telemetry", "Stop"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				body := h.all()[2].Body
				require.Equal(t, 4, number(t, body["used"]))
				require.Equal(t, "11111111-2222-4333-8444-555555555555", body["session_id"])
			},
		},
		{
			name:       "post names the open turn when asked to",
			steps:      "steps:\n  - {do: post, event: telemetry, turn: true, body: {used: 4}}\n  - {do: post, event: telemetry, turn: true, body: {prompt_id: other}}\n",
			wantEvents: []string{"SessionStart", "UserPromptSubmit", "telemetry", "telemetry", "Stop"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.Equal(t, h.named("UserPromptSubmit")[0]["prompt_id"], h.all()[2].Body["prompt_id"])
				require.Equal(t, "other", h.all()[3].Body["prompt_id"])
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			require.Equal(t, tc.wantEvents, h.Events())
			require.Equal(t, tc.wantSleeps, h.sleeper.Slept)
			verify(t, h, tc.check)
		})
	}
}

func TestTurnPostChecksTheReplyItExpects(t *testing.T) {
	tests := []struct {
		name   string
		steps  string
		status int
		check  func(*testing.T, *harness, error)
	}{
		{name: "matching", steps: "steps:\n  - {do: post, event: telemetry, reply: 422}\n", status: 422, check: requireReplyAccepted},
		{name: "mismatching", steps: "steps:\n  - {do: post, event: telemetry, reply: 422}\n", status: 200, check: requireReplyMismatch},
		{name: "accepted by default", steps: "steps:\n  - {do: post, event: telemetry, reply: 200}\n", status: 0, check: requireReplyAccepted},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			h.receiver.Status = tc.status
			tc.check(t, h, h.session.Prompt(context.Background(), "go"))
		})
	}
}

func requireReplyAccepted(
	t *testing.T,
	_ *harness,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
}

func requireReplyMismatch(
	t *testing.T,
	h *harness,
	err error,
) {
	t.Helper()
	var exit host.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, host.ExitReplyMismatch, exit.Code)
	require.Contains(t, h.out.String(), "wanted 422")
}

func TestTurnExitStopsTheProcessWithItsCode(t *testing.T) {
	tests := []struct {
		name  string
		steps string
		want  int
	}{
		{name: "default", steps: "steps:\n  - {do: exit}\n", want: 1},
		{name: "given", steps: "steps:\n  - {do: exit, code: 3}\n", want: 3},
		{name: "clean", steps: "steps:\n  - {do: exit, code: 0}\n", want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			err := h.session.Prompt(context.Background(), "go")
			var exit host.ExitError
			require.ErrorAs(t, err, &exit)
			require.Equal(t, tc.want, exit.Code)
			require.NotContains(t, h.Events(), "Stop")
		})
	}
}

func TestTurnHangHoldsUntilTheContextEnds(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: hang}\n", nil, "")
	err := h.promptUntilHeld("go")
	require.ErrorIs(t, err, context.Canceled)
	require.NotContains(t, h.Events(), "Stop")
}

func TestTurnQuitStopSaysItsFinalTextOnTheWayDown(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: quit-stop, message: LATE}\n  - {do: hang}\n", nil, "")
	require.ErrorIs(t, h.promptUntilHeld("go"), context.Canceled)
	require.NotContains(t, h.Events(), "Stop")

	h.session.Close(context.Background())

	require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "Stop", "SessionEnd"}, h.Events())
	require.Equal(t, "LATE", h.named("Stop")[0]["last_assistant_message"])
}

func TestTurnRetryDeliversTheToolAndItsPermissionTwiceAndFinishesTheToolOnce(t *testing.T) {
	h := newHarness(t, "steps:\n  - do: retry\n    name: Bash\n    kind: execute\n    target: touch X\n    ask: {message: Allow, tool_name: Bash, tool_target: touch X}\n    after:\n      - {do: text, text: landed, stream: false, every_ms: 1}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))

	require.ElementsMatch(t, []string{
		"SessionStart", "UserPromptSubmit", "PreToolUse", "PreToolUse", "PermissionRequest", "PermissionRequest",
		"MessageDisplay", "PostToolUse", "Stop",
	}, h.Events())
}

func TestTurnHoldsUntilTheNamedMessageArrives(t *testing.T) {
	for _, step := range []string{"{do: hold, on: start, until: go on}", "{do: compact, on: start, until: go on}"} {
		t.Run(step, func(t *testing.T) {
			h := newHarness(t, "steps:\n  - {do: echo, stream: false, on: start}\n  - "+step+"\n", nil, "")
			keys := h.takeKeyboard()
			done := h.promptInBackground("start")

			_, err := io.WriteString(keys, "not yet\nnow go on\n")

			require.NoError(t, err)
			require.NoError(t, <-done)
			require.Equal(t, []any{"start"}, h.stopReplies())
			require.Equal(t, "not yetnow go on", h.session.config.Input.Drain(), "what was typed is still to be answered")
		})
	}
}

func (h *harness) takeKeyboard() (keys *io.PipeWriter) {
	keyboard, keys := io.Pipe()
	h.t.Cleanup(func() { _ = keys.Close() })
	h.session.config.Input = terminal.NewInput(keyboard)
	return keys
}

func (h *harness) promptInBackground(
	text string,
) (done chan error) {
	done = make(chan error, 1)
	go func() { done <- h.session.Prompt(context.Background(), text) }()
	return done
}
