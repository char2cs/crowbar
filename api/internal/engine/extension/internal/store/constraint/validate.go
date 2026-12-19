package constraint

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func validate(
	rule Rule,
) error {
	if rule.On != Move && rule.On != FileWrite {
		return model.Invalid{Reason: "unknown constrained op " + string(rule.On)}
	}
	if rule.Effect != Deny && rule.Effect != Run {
		return model.Invalid{Reason: "unknown effect " + string(rule.Effect)}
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
		return model.Invalid{Reason: "deny needs a reason"}
	}
	if rule.Then != "" {
		return model.Invalid{Reason: "then is for run only"}
	}
	return nil
}

func validateRun(
	rule Rule,
) error {
	if rule.On != Move {
		return model.Invalid{Reason: "run applies to move only"}
	}
	if rule.Then == "" {
		return model.Invalid{Reason: "run needs then"}
	}
	return nil
}
