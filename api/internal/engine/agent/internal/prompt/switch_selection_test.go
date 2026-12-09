package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		name  string
		seed  func(*world, *testing.T)
		kinds int
	}{
		{"before any turn", (*world).untouched, 0},
		{"after a turn", (*world).turned, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.offers.models = []string{"m1"}
			w.offers.efforts = []string{"low"}
			tc.seed(w, t)
			before := w.state(t).Head()

			require.NoError(t, w.prompt.SetSelection(t.Context(), threadID, "m1", "low"))

			assert.Equal(t, before+int64(tc.kinds), w.state(t).Head())
		})
	}
}
