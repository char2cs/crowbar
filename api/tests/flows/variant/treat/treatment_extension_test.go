package treat_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestExtensionTreatmentsTargetTheFixtureExtensionOrBundledGit(t *testing.T) {
	tests := []struct {
		name  string
		given []arrange.Fixture
		want  string
	}{
		{name: "bundled git by default", want: "disable:git"},
		{name: "the sample extension when given", given: []arrange.Fixture{{Space: "main"}, {Extension: "sample"}}, want: "disable:workflow"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			job := double.JobOf(condition.VariantExtOff, []script.Step{double.Post("a")}, []script.Check{{Stream: "x"}}, tc.given...)
			require.NoError(t, play.NewPlayer(engine.V1, r).Execute(context.Background(), job))
			require.Contains(t, r.Ops(), tc.want)
		})
	}
}
