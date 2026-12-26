package verdict_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestCaseName(t *testing.T) {
	tests := []struct {
		name string
		in   verdict.Case
		want string
	}{
		{name: "api steady", in: verdict.Case{Surface: kind.SurfaceAPI, Variant: condition.VariantSteady}, want: "api/steady"},
		{name: "kill9", in: verdict.Case{Surface: kind.SurfaceCLI, Variant: "engine-kill9-tool.started"}, want: "cli/engine-kill9-tool.started"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.in.Name())
		})
	}
}
