package staged_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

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
