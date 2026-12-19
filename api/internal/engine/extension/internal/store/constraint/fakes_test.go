package constraint_test

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
)

func LockDeny() ruleset.Rule {
	return ruleset.Rule{On: ruleset.FileWrite, Effect: ruleset.Deny, Reason: "Read-only: this branch is locked"}
}
