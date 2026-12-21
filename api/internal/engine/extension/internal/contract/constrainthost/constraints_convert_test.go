package constrainthost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestConstraintsConvertEveryOpAndEffect(t *testing.T) {
	tests := []struct {
		name string
		rule wittypes.Constraint
		want constraint.Rule
	}{
		{
			name: "move deny",
			rule: wittypes.Constraint{On: wittypes.ConstrainedOpMove, Effect: wittypes.EffectDeny, Reason: "r"},
			want: constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: "r"},
		},
		{
			name: "file-write deny",
			rule: wittypes.Constraint{On: wittypes.ConstrainedOpFileWrite, Effect: wittypes.EffectDeny, Reason: "r"},
			want: constraint.Rule{On: constraint.FileWrite, Effect: constraint.Deny, Reason: "r"},
		},
		{
			name: "move run with then",
			rule: wittypes.Constraint{On: wittypes.ConstrainedOpMove, Effect: wittypes.EffectRun, Reason: "r", Then: ptr("act")},
			want: constraint.Rule{On: constraint.Move, Effect: constraint.Run, Reason: "r", Then: "act"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()

			result, err := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "wt-1"}, []wittypes.Constraint{tt.rule})
			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, []constraint.Rule{tt.want}, rig.store.rules["git/wt-1"])
		})
	}
}
