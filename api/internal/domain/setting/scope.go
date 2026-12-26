package setting

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Scope string

const (
	ScopeGlobal Scope = "global"
	ScopeSpace  Scope = "space"
)

func ParseScope(
	raw string,
) (
	scope Scope,
	err error,
) {
	switch Scope(raw) {
	case ScopeGlobal:
		return ScopeGlobal, nil
	case ScopeSpace:
		return ScopeSpace, nil
	}
	return "", problem.New(
		problem.InvalidArgument,
		fmt.Sprintf("setting scope %q must be %s or %s", raw, ScopeGlobal, ScopeSpace),
	)
}

func (s Scope) String() string { return string(s) }
