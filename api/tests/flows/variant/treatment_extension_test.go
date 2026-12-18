package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestExtensionTreatmentsTargetTheFixtureExtensionOrBundledGit(t *testing.T) {
	tests := []struct {
		name  string
		given []scenario.Fixture
		want  string
	}{
		{name: "bundled git by default", want: "disable:git"},
		{name: "the sample extension when given", given: []scenario.Fixture{{Space: "main"}, {Extension: "sample"}}, want: "disable:workflow"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			job := jobOf(scenario.VariantExtOff, []scenario.Step{post("a")}, []scenario.Check{{Stream: "x"}}, tc.given...)
			require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))
			require.Contains(t, r.ops(), tc.want)
		})
	}
}
