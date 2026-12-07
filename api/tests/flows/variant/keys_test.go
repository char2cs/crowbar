package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestKeysWithoutAShellReportErrNoShell(t *testing.T) {
	tests := []struct {
		name string
		step scenario.Step
	}{
		{name: "key", step: scenario.Step{Key: "mod+n"}},
		{name: "type", step: scenario.Step{Type: "hello"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, runWithoutShell(t, tc.step), variant.ErrNoShell)
		})
	}
}
