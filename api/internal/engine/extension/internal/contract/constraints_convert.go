package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func convertConstraint(
	rule wit.Constraint,
) (
	converted constraint.Rule,
) {
	converted = constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: rule.Reason}
	if rule.On == wit.ConstrainedOpFileWrite {
		converted.On = constraint.FileWrite
	}
	if rule.Effect == wit.EffectRun {
		converted.Effect = constraint.Run
	}
	if rule.Then != nil {
		converted.Then = *rule.Then
	}
	return converted
}
