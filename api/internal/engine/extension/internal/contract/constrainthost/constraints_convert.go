package constrainthost

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func convertConstraint(
	rule wittypes.Constraint,
) (
	converted constraint.Rule,
) {
	converted = constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: rule.Reason}
	if rule.On == wittypes.ConstrainedOpFileWrite {
		converted.On = constraint.FileWrite
	}
	if rule.Effect == wittypes.EffectRun {
		converted.Effect = constraint.Run
	}
	if rule.Then != nil {
		converted.Then = *rule.Then
	}
	return converted
}
