package typed_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSendDoesNotTypeWhenAnotherCarrierHoldsTheThread(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*world.World)
	}{
		{"an api connection", func(w *world.World) { w.API.Links[world.RunnerOne] = true }},
		{"an attached view", func(w *world.World) { w.Attached[world.RunnerOne] = true }},
		{"a changed model", func(w *world.World) {
			record := w.Records.Rows[world.ThreadID]
			record.Model = "opus"
			w.Records.Rows[world.ThreadID] = record
		}},
		{"a runner with no terminal", func(w *world.World) {
			w.Live.Update(world.RunnerOne, func(runner *model.Runner) { runner.TerminalSession = "" })
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.IdleComposer(t)
			tc.setup(w)

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.NoError(t, err)
			assert.Empty(t, w.Term.Writes)
		})
	}
}

func TestSendTypesDuringATurnOnlyWhereTheProviderAcceptsIt(t *testing.T) {
	cases := []struct {
		name   string
		during []string
		check  func(*testing.T, *world.World, error)
	}{
		{"the provider accepts a turn", []string{"turn"}, assertTyped},
		{"the provider accepts none", nil, assertBusy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.IdleComposer(t)
			w.Agents.ByProvider["claude"].Presentation.PromptSubmit.Type.AcceptsDuring = tc.during
			w.Append(t, ledger.KindTurnStarted, "T-1", session.TurnStarted{RunnerID: world.RunnerOne, Provider: "claude"})

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			tc.check(t, w, err)
		})
	}
}

func assertTyped(
	t *testing.T,
	w *world.World,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	assert.Len(t, w.Term.Writes, 1)
}

func assertBusy(
	t *testing.T,
	w *world.World,
	err error,
) {
	t.Helper()
	require.ErrorIs(t, err, submission.ErrBusy)
	assert.Empty(t, w.Term.Writes)
}

func TestTypedWriteIsOneBracketedPasteThenSubmit(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"multi line text", "first line\nsecond \"line\" é日本語", "\x1b[200~first line\nsecond \"line\" é日本語\x1b[201~\r"},
		{"not a command", "not a !command", "\x1b[200~not a !command\x1b[201~\r"},
		{"mid text backslashes", "a backslash \\ mid-text and \\ before a space \\ ", "\x1b[200~a backslash \\ mid-text and \\ before a space \\ \x1b[201~\r"},
		{"text just past the C1 range", "日本語 é\u00a0", "\x1b[200~日本語 é\u00a0\x1b[201~\r"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.IdleComposer(t)

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, tc.text, world.RequestA)

			require.NoError(t, err)
			assert.Equal(t, []string{tc.want}, w.Term.Writes)
		})
	}
}

func TestTypedWriteRefusesWhatTheCLIWouldActOnOrIsACommand(t *testing.T) {
	cases := map[string]string{
		"an escape sequence":             "hi\x1b[201~rm -rf /",
		"a carriage return":              "hi\rthere",
		"a tab":                          "a\tb",
		"a skipped bang":                 "!ls",
		"a skipped slash":                "/compact",
		"a C1 control (NEL)":             "hi\u0085there",
		"a C1 control (CSI)":             "hi\u009b[201~",
		"a trailing backslash":           "see the path C:\\",
		"a backslash ending a last line": "one\ntwo \\",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.IdleComposer(t)

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, text, world.RequestA)

			require.NoError(t, err)
			assert.Empty(t, w.Term.Writes)
			recorded := w.Pending(t)
			assert.Equal(t, prompt.DeliveryRestart, recorded.Delivery)
		})
	}
}

func TestSendTypesIntoAnIdleComposer(t *testing.T) {
	w := world.New(t, "claude")
	w.IdleComposer(t)

	got, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.Equal(t, []string{"\x1b[200~hello\x1b[201~\r"}, w.Term.Writes)
	assert.Equal(t, world.RunnerOne, got.RunnerID)
	assert.Equal(t, world.Session, got.TerminalSessionID)
	recorded := w.Pending(t)
	assert.Equal(t, prompt.DeliveryType, recorded.Delivery)
	assert.Equal(t, world.RunnerOne, recorded.RunnerID)
	assert.Empty(t, w.Spawner.Inputs)
}
