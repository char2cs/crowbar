package staged_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetSelectionStoresTheSelectionOfAnUntouchedThread(t *testing.T) {
	w := world.New(t, "claude")
	w.Offers.ModelList = []string{"m1"}
	w.Offers.EffortList = []string{"low"}

	require.NoError(t, w.Prompt.SetSelection(t.Context(), world.ThreadID, "m1", "low"))

	record := w.Records.Rows[world.ThreadID]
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
			w := world.New(t, "claude")
			w.Offers.ModelList = []string{"m1"}
			w.Offers.EffortList = []string{"low"}

			err := w.Prompt.SetSelection(t.Context(), world.ThreadID, tc.model, tc.effort)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, w.Records.Rows[world.ThreadID].Model)
		})
	}
}

func TestSetSelectionAcceptsAnythingFromAProviderThatDiscoversModels(t *testing.T) {
	w := world.New(t, "codex")

	err := w.Prompt.SetSelection(t.Context(), world.ThreadID, "whatever", "")

	require.NoError(t, err)
}

func TestSetSelectionDividesTheChatOnlyAfterItsFirstTurn(t *testing.T) {
	cases := []struct {
		name  string
		seed  func(*world.World, *testing.T)
		kinds int
	}{
		{"before any turn", (*world.World).Untouched, 0},
		{"after a turn", (*world.World).Turned, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Offers.ModelList = []string{"m1"}
			w.Offers.EffortList = []string{"low"}
			tc.seed(w, t)
			before := w.State(t).Head()

			require.NoError(t, w.Prompt.SetSelection(t.Context(), world.ThreadID, "m1", "low"))

			assert.Equal(t, before+int64(tc.kinds), w.State(t).Head())
		})
	}
}
