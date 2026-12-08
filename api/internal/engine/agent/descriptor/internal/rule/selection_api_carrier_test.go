package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestSelection_RejectsAnAPITransportSelectionWithNoAPICarrier(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"model declares no api_apply",
			func(d *spec.Descriptor) {
				d.Effort.APIApply = []spec.InjectStep{passArg(map[string]any{"arg": "-c", "value": `e="{effort}"`})}
			},
			"model.api_apply is empty",
		},
		{
			"effort declares no api_apply",
			func(d *spec.Descriptor) {
				d.Model.APIApply = []spec.InjectStep{passArg(map[string]any{"arg": "-c", "value": `m="{model}"`})}
			},
			"effort.api_apply is empty",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := withSelection(withAPITransport(valid()))
			tc.mutate(d)

			err := rule.Apply(d)

			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestSelection_AcceptsAnAPITransportSelectionThatDeclaresBothCarriers(t *testing.T) {
	d := withSelection(withAPITransport(valid()))
	d.Model.APIApply = []spec.InjectStep{passArg(map[string]any{"arg": "-c", "value": `m="{model}"`})}
	d.Effort.APIApply = []spec.InjectStep{passArg(map[string]any{"arg": "-c", "value": `e="{effort}"`})}

	assert.NoError(t, rule.Apply(d))
}

func TestSelection_AHooksTransportSelectionNeedsNoAPICarrier(t *testing.T) {
	assert.NoError(t, rule.Apply(withSelection(valid())))
}
