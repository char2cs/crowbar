package constrainthost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/constrainthost/constrainttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestConstraintsConvertEveryOpAndEffect(t *testing.T) {
	tests := []struct {
		name string
		rule runtime.Constraint
		want ruleset.Rule
	}{
		{
			name: "move deny",
			rule: runtime.Constraint{On: runtime.ConstrainedOpMove, Effect: runtime.EffectDeny, Reason: "r"},
			want: ruleset.Rule{On: ruleset.Move, Effect: ruleset.Deny, Reason: "r"},
		},
		{
			name: "file-write deny",
			rule: runtime.Constraint{On: runtime.ConstrainedOpFileWrite, Effect: runtime.EffectDeny, Reason: "r"},
			want: ruleset.Rule{On: ruleset.FileWrite, Effect: ruleset.Deny, Reason: "r"},
		},
		{
			name: "move run with then",
			rule: runtime.Constraint{On: runtime.ConstrainedOpMove, Effect: runtime.EffectRun, Reason: "r", Then: foldertest.Ptr("act")},
			want: ruleset.Rule{On: ruleset.Move, Effect: ruleset.Run, Reason: "r", Then: "act"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := constrainttest.NewConstraintRig()

			result, err := rig.Imports.Set(storagetest.CallContext(), runtime.TargetFolder{Value: "wt-1"}, []runtime.Constraint{tt.rule})
			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, []ruleset.Rule{tt.want}, rig.Store.Rules["git/wt-1"])
		})
	}
}
