package git

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func NewRoots(
	call func() guest.Call,
	space Space,
) worktree.Roots {
	return func() []string {
		roots, err := space.Roots(call().SpaceID)
		if err != nil {
			return nil
		}
		return roots
	}
}
