package constraint

import (
	rule "github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
)

type Rules interface {
	Set(
		folder string,
		rules []rule.Rule,
	) error
	Clear(folder string) error
}
