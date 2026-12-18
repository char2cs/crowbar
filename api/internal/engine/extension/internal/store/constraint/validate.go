package constraint

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
)

func validate(
	rule ruleset.Rule,
) error {
	if rule.On != ruleset.Move && rule.On != ruleset.FileWrite {
		return fault.Invalid{Reason: "unknown constrained op " + string(rule.On)}
	}
	if rule.Effect != ruleset.Deny && rule.Effect != ruleset.Run {
		return fault.Invalid{Reason: "unknown effect " + string(rule.Effect)}
	}
	if rule.Effect == ruleset.Deny {
		return validateDeny(rule)
	}
	return validateRun(rule)
}

func validateDeny(
	rule ruleset.Rule,
) error {
	if rule.Reason == "" {
		return fault.Invalid{Reason: "deny needs a reason"}
	}
	if rule.Then != "" {
		return fault.Invalid{Reason: "then is for run only"}
	}
	return nil
}

func validateRun(
	rule ruleset.Rule,
) error {
	if rule.On != ruleset.Move {
		return fault.Invalid{Reason: "run applies to move only"}
	}
	if rule.Then == "" {
		return fault.Invalid{Reason: "run needs then"}
	}
	return nil
}
