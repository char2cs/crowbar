package sender_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/domain/chat"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestSendAssemblesTheHandoffOnlyUntilTheOutgoingRunnerHasTurned(t *testing.T) {
	cases := []struct {
		name      string
		seed      func(*world.World, *testing.T)
		assembled int
	}{
		{"the outgoing runner has not turned, planned again after it quits", (*world.World).Untouched, 2},
		{"the outgoing runner has turned", (*world.World).Turned, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			tc.seed(w, t)

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.NoError(t, err)
			assert.Equal(t, tc.assembled, w.Handoffs.Assembled)
		})
	}
}

func TestSendHandsOffFromTheLastTurnOnTheResumedSession(t *testing.T) {
	w := world.New(t, "claude")
	older, newer := time.Unix(100, 0), time.Unix(200, 0)
	w.Handoffs.Past = []chat.LedgerTurn{
		{Provider: "claude", SessionID: "s-1", At: newer},
		{Provider: "claude", SessionID: "s-1", At: older},
		{Provider: "claude", SessionID: "other", At: time.Unix(300, 0)},
	}
	w.Append(t, ledger.KindSessionBound, "", session.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: runner.CauseAssigned,
	})
	w.Append(t, ledger.KindTurnStarted, "T-1", session.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := prompt.EndTurn(w.State(t), prompt.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), world.ThreadID, ended...)
	require.NoError(t, err)

	_, err = w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.Equal(t, newer, w.Handoffs.LeftAt)
	assert.True(t, w.Handoffs.Resuming)
}

func TestSendTypedFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
	}{
		{"a vanished world.Session", port.ErrTerminalSessionNotFound, submission.ErrSessionUnavailable, prompt.ReasonDeliveryFailed},
		{"an unknown failure", assert.AnError, submission.ErrOutcomeUnknown, prompt.ReasonDeliveryFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.IdleComposer(t)
			w.Term.Err = tc.err

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.Pending(t)
			assert.Equal(t, prompt.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
		})
	}
}
