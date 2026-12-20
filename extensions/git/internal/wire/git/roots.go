package git

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	gitport "github.com/char2cs/crowbar/extensions/git/internal/wire/git/port"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

func NewRoots(
	call func() invocation.Call,
	space gitport.Space,
) port.Roots {
	return func() []string {
		roots, err := space.Roots(call().SpaceID)
		if err != nil {
			return nil
		}
		return roots
	}
}
