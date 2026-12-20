package switcher_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/domain/chat"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSendWithSwitchToAnotherProviderLaunchesThatProvider(t *testing.T) {
	w := world.New(t, "claude")
	selection := &chat.Selection{Model: "m1"}
	w.Offers.ModelList = []string{"m1"}

	got, err := w.Prompt.SendWithSwitch(t.Context(), world.ThreadID, "hello", world.RequestA, "codex", selection)

	require.NoError(t, err)
	require.Len(t, w.Spawner.Inputs, 1)
	assert.Equal(t, selection, w.Spawner.Inputs[0].Selection)
	assert.Equal(t, got.RunnerID, w.Spawner.Inputs[0].RunnerID)
	provider, _ := w.Live.ByThread(world.ThreadID)
	assert.Equal(t, "codex", provider.ProviderID)
}

func TestSendWithSwitchToTheLiveProviderCommitsTheStagedSelectionAndRestartsToApplyIt(t *testing.T) {
	w := world.New(t, "claude")
	w.IdleComposer(t)
	w.Offers.ModelList = []string{"m1"}
	w.Append(t, ledger.KindTurnStarted, "T-1", session.TurnStarted{RunnerID: "old", Provider: "claude"})
	ended, err := prompt.EndTurn(w.State(t), prompt.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), world.ThreadID, ended...)
	require.NoError(t, err)

	_, err = w.Prompt.SendWithSwitch(t.Context(), world.ThreadID, "hello", world.RequestA, "claude", &chat.Selection{Model: "m1"})

	require.NoError(t, err)
	assert.Equal(t, "m1", w.Records.Rows[world.ThreadID].Model)
	assert.Empty(t, w.Term.Writes)
	assert.Len(t, w.Spawner.Inputs, 1)
}

func TestSendWithSwitchRefusesASelectionTheProviderDoesNotDeclare(t *testing.T) {
	cases := []struct {
		name      string
		selection chat.Selection
	}{
		{"an unknown model", chat.Selection{Model: "nope"}},
		{"an unknown effort", chat.Selection{Model: "m1", Effort: "nope"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Offers.ModelList = []string{"m1"}
			w.Offers.EffortList = []string{"low"}

			_, err := w.Prompt.SendWithSwitch(t.Context(), world.ThreadID, "hello", world.RequestA, "", &tc.selection)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, w.Spawner.Inputs)
		})
	}
}

func TestSendWithSwitchWithAnEmptySelectionValidatesNothing(t *testing.T) {
	w := world.New(t, "claude")
	w.IdleComposer(t)

	_, err := w.Prompt.SendWithSwitch(t.Context(), world.ThreadID, "hello", world.RequestA, "", &chat.Selection{})

	require.NoError(t, err)
}

func TestSendWithSwitchRefusesADisabledProvider(t *testing.T) {
	w := world.New(t, "claude")
	w.Live.Remove(world.RunnerOne)
	w.Providers.Err = problem.ErrConflict

	_, err := w.Prompt.SendWithSwitch(t.Context(), world.ThreadID, "hello", world.RequestA, "", nil)

	require.ErrorIs(t, err, problem.ErrConflict)
	assert.Empty(t, w.Spawner.Inputs)
}
