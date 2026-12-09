package prompt_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestSendWithAnApiOnlyProviderCarriesNoPromptSteps(t *testing.T) {
	w := newWorld(t, "hermes")

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	assert.Empty(t, w.spawner.inputs[0].FinalSteps)
}

func TestSendWithAProviderThatCannotSubmitPromptsIsUnsupported(t *testing.T) {
	w := newWorld(t, "claude")
	w.agents.byProvider["claude"].Presentation.PromptSubmit = nil

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, prompt.ErrUnsupported)
	assert.Empty(t, w.spawner.inputs)
}

func TestSendWithAProviderThatCannotResumeIsUnsupported(t *testing.T) {
	w := newWorld(t, "claude")
	w.agents.byProvider["claude"].Session.Resume = nil
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, prompt.ErrUnsupported)
}

func TestSendAssemblesTheHandoffOnlyUntilTheOutgoingRunnerHasTurned(t *testing.T) {
	cases := []struct {
		name      string
		turned    bool
		assembled int
	}{
		{"the outgoing runner has not turned, planned again after it quits", false, 2},
		{"the outgoing runner has turned", true, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			if tc.turned {
				w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: "claude"})
				ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
				require.NoError(t, err)
				_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
				require.NoError(t, err)
			}

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, tc.assembled, w.handoffs.assembled)
		})
	}
}

func TestSendHandsOffFromTheLastTurnOnTheResumedSession(t *testing.T) {
	w := newWorld(t, "claude")
	older, newer := time.Unix(100, 0), time.Unix(200, 0)
	w.handoffs.turns = []domain.LedgerTurn{
		{Provider: "claude", SessionID: "s-1", At: newer},
		{Provider: "claude", SessionID: "s-1", At: older},
		{Provider: "claude", SessionID: "other", At: time.Unix(300, 0)},
	}
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Equal(t, newer, w.handoffs.leftAt)
	assert.True(t, w.handoffs.resuming)
}
