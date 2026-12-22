package wire

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	gitport "github.com/char2cs/crowbar/extensions/git/internal/wire/port"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func NewOwnership(
	call func() invocation.Call,
	source gitport.Worktrees,
) worktree.Ownership {
	return func() (
		paths []string,
		err error,
	) {
		paths, err = source.Worktrees(call().SpaceID)
		if err != nil {
			return nil, fmt.Errorf("wire: owned worktrees: %w", err)
		}
		return paths, nil
	}
}
