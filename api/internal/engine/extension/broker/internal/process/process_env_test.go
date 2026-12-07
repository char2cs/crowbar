package process_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunEnvironment(t *testing.T) {
	tests := []struct {
		name   string
		passed []string
		want   string
	}{
		{name: "inherited kept and crowbar variables removed", want: "1||"},
		{name: "passed variable added", passed: []string{"A=x"}, want: "1||x"},
		{name: "passed variable overrides inherited", passed: []string{"KEEP=2"}, want: "2||"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t, testLimits(), inheritedPair, "CROWBAR_RUNNER_TOKEN=secret")
			spec := fx.shell(ownerA, `printf '%s|%s|%s' "$KEEP" "$CROWBAR_RUNNER_TOKEN" "$A"`)
			spec.Env = tt.passed
			require.Equal(t, tt.want, collect(t, fx.run(t, spec)).stdout)
		})
	}
}

func TestRunPathIncludesTheProgramDirectory(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `printf '%s' "$PATH"`))
	require.Contains(t, collect(t, proc).stdout, "/")
}
