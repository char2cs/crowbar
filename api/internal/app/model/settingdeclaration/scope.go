package settingdeclaration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func CheckSpace(
	decl Declaration,
	space string,
) error {
	if decl.Scope == domainsetting.ScopeGlobal && space != "" {
		return problem.New(problem.InvalidArgument, fmt.Sprintf("setting %s is global and takes no Space", decl.Key))
	}
	if decl.Scope == domainsetting.ScopeSpace && space == "" {
		return problem.New(problem.InvalidArgument, fmt.Sprintf("setting %s is per Space; name the Space", decl.Key))
	}
	return nil
}

func ScopedSpace(
	decl Declaration,
	space string,
) string {
	if decl.Scope == domainsetting.ScopeGlobal {
		return ""
	}
	return space
}
