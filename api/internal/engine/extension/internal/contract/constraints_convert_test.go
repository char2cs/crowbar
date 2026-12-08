package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestConstraintsConvertEveryOpAndEffect(t *testing.T) {
	tests := []struct {
		name string
		rule runtime.Constraint
		want constraint.Rule
	}{
		{
			name: "move deny",
			rule: runtime.Constraint{On: runtime.ConstrainedOpMove, Effect: runtime.EffectDeny, Reason: "r"},
			want: constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: "r"},
		},
		{
			name: "file-write deny",
			rule: runtime.Constraint{On: runtime.ConstrainedOpFileWrite, Effect: runtime.EffectDeny, Reason: "r"},
			want: constraint.Rule{On: constraint.FileWrite, Effect: constraint.Deny, Reason: "r"},
		},
		{
			name: "move run with then",
			rule: runtime.Constraint{On: runtime.ConstrainedOpMove, Effect: runtime.EffectRun, Reason: "r", Then: ptr("act")},
			want: constraint.Rule{On: constraint.Move, Effect: constraint.Run, Reason: "r", Then: "act"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()

			result, err := rig.imports.Set(callContext(), runtime.TargetFolder{Value: "wt-1"}, []runtime.Constraint{tt.rule})
			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, []constraint.Rule{tt.want}, rig.store.rules["git/wt-1"])
		})
	}
}
