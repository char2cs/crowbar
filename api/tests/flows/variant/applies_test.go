package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

type writesStateCase struct {
	name    string
	step    scenario.Step
	wantErr error
}

func checkWritesState(
	t *testing.T,
	tc writesStateCase,
) {
	t.Helper()
	declared := scenario.Scenario{
		ID:       "UF-SPC-01",
		Surfaces: []scenario.Surface{scenario.SurfaceAPI},
		Variants: []scenario.Variant{"engine-kill9-step"},
		When:     []scenario.Step{tc.step},
	}
	_, err := variant.Expand(entryOf("UF-SPC-01", registry.DestinationEngine), declared)
	require.ErrorIs(t, err, tc.wantErr)
}

func TestAppliesWritesState(t *testing.T) {
	tests := []writesStateCase{
		{name: "post", step: scenario.Step{Post: &scenario.Call{Action: "a"}}},
		{name: "cli", step: scenario.Step{CLI: &scenario.CLICall{Args: []string{"pair"}}}},
		{name: "key", step: scenario.Step{Key: "mod+n"}},
		{name: "type", step: scenario.Step{Type: "hello"}},
		{name: "get", step: scenario.Step{Get: &scenario.Call{Action: "a"}}, wantErr: variant.ErrNotApplicable},
		{name: "wait", step: scenario.Step{WaitFor: &scenario.WaitFor{Event: "e"}}, wantErr: variant.ErrNotApplicable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkWritesState(t, tc)
		})
	}
}
