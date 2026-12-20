package git

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

func NewRoots(
	call func() invocation.Call,
	space Space,
) port.Roots {
	return func() []string {
		roots, err := space.Roots(call().SpaceID)
		if err != nil {
			return nil
		}
		return roots
	}
}
