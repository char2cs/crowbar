package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestConstraintsConvertEveryOpAndEffect(t *testing.T) {
	tests := []struct {
		name string
		rule wit.Constraint
		want constraint.Rule
	}{
		{
			name: "move deny",
			rule: wit.Constraint{On: wit.ConstrainedOpMove, Effect: wit.EffectDeny, Reason: "r"},
			want: constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: "r"},
		},
		{
			name: "file-write deny",
			rule: wit.Constraint{On: wit.ConstrainedOpFileWrite, Effect: wit.EffectDeny, Reason: "r"},
			want: constraint.Rule{On: constraint.FileWrite, Effect: constraint.Deny, Reason: "r"},
		},
		{
			name: "move run with then",
			rule: wit.Constraint{On: wit.ConstrainedOpMove, Effect: wit.EffectRun, Reason: "r", Then: ptr("act")},
			want: constraint.Rule{On: constraint.Move, Effect: constraint.Run, Reason: "r", Then: "act"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newConstraintRig()

			result, err := rig.imports.Set(callContext(), wit.TargetFolder{Value: "wt-1"}, []wit.Constraint{tt.rule})
			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, []constraint.Rule{tt.want}, rig.store.rules["git/wt-1"])
		})
	}
}
