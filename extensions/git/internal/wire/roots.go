package wire

import (
	gitport "github.com/char2cs/crowbar/extensions/git/internal/wire/port"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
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
