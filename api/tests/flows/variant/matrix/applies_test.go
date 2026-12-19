package matrix_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/matrix"
)

type writesStateCase struct {
	name    string
	step    script.Step
	wantErr error
}

func checkWritesState(
	t *testing.T,
	tc writesStateCase,
) {
	t.Helper()
	declared := scenario.Scenario{
		ID:       "UF-SPC-01",
		Surfaces: []kind.Surface{kind.SurfaceAPI},
		Variants: []condition.Variant{"engine-kill9-step"},
		When:     []script.Step{tc.step},
	}
	_, err := matrix.Expand(entryOf("UF-SPC-01", entry.DestinationEngine), declared)
	require.ErrorIs(t, err, tc.wantErr)
}

func TestAppliesWritesState(t *testing.T) {
	tests := []writesStateCase{
		{name: "post", step: script.Step{Post: &invoke.Call{Action: "a"}}},
		{name: "cli", step: script.Step{CLI: &invoke.CLICall{Args: []string{"pair"}}}},
		{name: "key", step: script.Step{Key: "mod+n"}},
		{name: "type", step: script.Step{Type: "hello"}},
		{name: "get", step: script.Step{Get: &invoke.Call{Action: "a"}}, wantErr: matrix.ErrNotApplicable},
		{name: "wait", step: script.Step{WaitFor: &invoke.WaitFor{Event: "e"}}, wantErr: matrix.ErrNotApplicable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkWritesState(t, tc)
		})
	}
}
