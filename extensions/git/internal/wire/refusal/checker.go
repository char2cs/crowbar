package refusal

import (
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type Checker interface {
	Check(
		owner string,
		operation scope.Operation,
	) error
}
