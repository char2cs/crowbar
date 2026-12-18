package constrainthost

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func convertConstraint(
	rule runtime.Constraint,
) (
	converted ruleset.Rule,
) {
	converted = ruleset.Rule{On: ruleset.Move, Effect: ruleset.Deny, Reason: rule.Reason}
	if rule.On == runtime.ConstrainedOpFileWrite {
		converted.On = ruleset.FileWrite
	}
	if rule.Effect == runtime.EffectRun {
		converted.Effect = ruleset.Run
	}
	if rule.Then != nil {
		converted.Then = *rule.Then
	}
	return converted
}
