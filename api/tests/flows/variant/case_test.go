package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestCaseName(t *testing.T) {
	tests := []struct {
		name string
		in   variant.Case
		want string
	}{
		{name: "api steady", in: variant.Case{Surface: scenario.SurfaceAPI, Variant: scenario.VariantSteady}, want: "api/steady"},
		{name: "kill9", in: variant.Case{Surface: scenario.SurfaceCLI, Variant: "engine-kill9-tool.started"}, want: "cli/engine-kill9-tool.started"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.in.Name())
		})
	}
}
