package staged_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelectorValidate_RefusesWhatTheProviderDoesNotDeclare(t *testing.T) {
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
			chosen := newSelections()

			err := chosen.selector(&descriptor.Descriptor{ID: "claude"}, newLedger()).Set(t.Context(), threadID, tc.model, tc.effort)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, chosen.row.Model)
		})
	}
}

func TestSelectorValidate_AcceptsAnythingFromAProviderThatDiscoversModels(t *testing.T) {
	chosen := newSelections()
	chosen.models, chosen.efforts = nil, nil
	discovering, err := descriptor.New("").Get(t.Context(), "codex", nil)
	require.NoError(t, err)

	err = chosen.selector(discovering, newLedger()).Validate(t.Context(), threadID, "codex", &selection.Chat{Model: "whatever"})

	require.NoError(t, err)
}
