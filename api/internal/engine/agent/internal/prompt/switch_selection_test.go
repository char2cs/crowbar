package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSetSelectionStoresTheSelectionOfAnUntouchedThread(t *testing.T) {
	w := newWorld(t, "claude")
	w.offers.models = []string{"m1"}
	w.offers.efforts = []string{"low"}

	require.NoError(t, w.prompt.SetSelection(t.Context(), threadID, "m1", "low"))

	record := w.records.rows[threadID]
	assert.Equal(t, "m1", record.Model)
	assert.Equal(t, "low", record.Effort)
}

func TestSetSelectionRefusesWhatTheProviderDoesNotDeclare(t *testing.T) {
	cases := []struct {
		name   string
		model  string
		effort string
	}{
		{"an unknown model", "nope", ""},
		{"an unknown effort", "m1", "nope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.offers.models = []string{"m1"}
			w.offers.efforts = []string{"low"}

			err := w.prompt.SetSelection(t.Context(), threadID, tc.model, tc.effort)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, w.records.rows[threadID].Model)
		})
	}
}

func TestSetSelectionAcceptsAnythingFromAProviderThatDiscoversModels(t *testing.T) {
	w := newWorld(t, "codex")

	err := w.prompt.SetSelection(t.Context(), threadID, "whatever", "")

	require.NoError(t, err)
}

func TestSetSelectionDividesTheChatOnlyAfterItsFirstTurn(t *testing.T) {
	cases := []struct {
		name   string
		turned bool
		kinds  int
	}{
		{"before any turn", false, 0},
		{"after a turn", true, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.offers.models = []string{"m1"}
			w.offers.efforts = []string{"low"}
			if tc.turned {
				w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: "claude"})
				ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
				require.NoError(t, err)
				_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
				require.NoError(t, err)
			}
			before := w.state(t).Head()

			require.NoError(t, w.prompt.SetSelection(t.Context(), threadID, "m1", "low"))

			assert.Equal(t, before+int64(tc.kinds), w.state(t).Head())
		})
	}
}
