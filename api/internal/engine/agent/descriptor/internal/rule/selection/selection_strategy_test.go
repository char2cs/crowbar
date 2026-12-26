package selection_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestSelection_AcceptsBothBlocksAndTheirAbsence(t *testing.T) {
	require.NoError(t, rule.Apply(withSelection(valid())))

	require.NoError(t, rule.Apply(valid()))
}

func TestSelection_RejectsTheBrokenShapes(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"model strategy is not restart_tui",
			func(d *spec.Descriptor) { d.Model.Strategy = "live_switch" },
			"model.strategy must be",
		},
		{
			"effort strategy is not restart_tui",
			func(d *spec.Descriptor) { d.Effort.Strategy = "" },
			"effort.strategy must be",
		},
		{
			"model declares no apply",
			func(d *spec.Descriptor) { d.Model.Apply = nil },
			"model.apply is empty",
		},
		{
			"effort declares no apply",
			func(d *spec.Descriptor) { d.Effort.Apply = nil },
			"effort.apply is empty",
		},
		{
			"model catalogue holds an empty id",
			func(d *spec.Descriptor) { d.Model.Available = []string{"sonnet", ""} },
			"model.available[1] is empty",
		},
		{
			"effort catalogue keys nothing",
			func(d *spec.Descriptor) { d.Effort.Available = map[string][]string{} },
			"effort.available declares no models",
		},
		{
			"effort catalogue holds an empty list",
			func(d *spec.Descriptor) { d.Effort.Available = map[string][]string{"opus": {}} },
			`effort.available["opus"] is empty`,
		},
		{
			"effort catalogue holds an empty level",
			func(d *spec.Descriptor) { d.Effort.Available = map[string][]string{"opus": {"low", ""}} },
			`effort.available["opus"][1] is empty`,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withSelection(valid())
			tc.mutate(d)
			err := rule.Apply(d)
			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}
