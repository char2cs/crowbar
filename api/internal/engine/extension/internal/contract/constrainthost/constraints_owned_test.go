package constrainthost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestConstraintsOwnershipAsksTheOwnersFoldersInTheCallsSpace(t *testing.T) {
	tests := []struct {
		name   string
		target string
		failed bool
	}{
		{name: "an owned folder", target: "repo-1"},
		{name: "an unknown folder", target: "nope", failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()

			result, err := rig.imports.Clear(callContext(), wittypes.TargetFolder{Value: tt.target})

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, []string{"git@space-1"}, rig.folders.asked)
		})
	}
}
