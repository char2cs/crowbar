package constraint

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func validate(
	rule Rule,
) error {
	if rule.On != Move && rule.On != FileWrite {
		return fault.Invalid{Reason: "unknown constrained op " + string(rule.On)}
	}
	if rule.Effect != Deny && rule.Effect != Run {
		return fault.Invalid{Reason: "unknown effect " + string(rule.Effect)}
	}
	if rule.Effect == Deny {
		return validateDeny(rule)
	}
	return validateRun(rule)
}

func validateDeny(
	rule Rule,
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
	rule Rule,
) error {
	if rule.On != Move {
		return fault.Invalid{Reason: "run applies to move only"}
	}
	if rule.Then == "" {
		return fault.Invalid{Reason: "run needs then"}
	}
	return nil
}
