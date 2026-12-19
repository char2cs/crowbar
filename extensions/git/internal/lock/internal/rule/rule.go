package rule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
)

type Rule struct {
	On     scope.RuleOn
	Effect scope.Effect
	Reason string
	Then   string
}
