package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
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
		{name: "the sample extension when given", given: []scenario.Fixture{{Space: "main"}, {Extension: "sample"}}, want: "disable:sample"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			job := jobOf(scenario.VariantExtOff, []scenario.Step{post("a")}, []scenario.Check{{Stream: "x"}}, tc.given...)
			require.NoError(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job))
			require.Contains(t, r.ops(), tc.want)
		})
	}
}

func TestExtOnAfterOffStillReportsTheWhenFailure(t *testing.T) {
	r := newRig()
	r.failOn["do:/a"] = errBoom
	job := jobOf(scenario.VariantExtOnAfterOff, []scenario.Step{post("a")}, []scenario.Check{{Stream: "x"}})
	require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), errBoom)
	require.Contains(t, r.ops(), "enable:git")
}
