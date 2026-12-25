package wire

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	gitport "github.com/char2cs/crowbar/extensions/git/internal/wire/port"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type ownership struct {
	call   func() invocation.Call
	source gitport.Worktrees
}

func NewOwnership(
	call func() invocation.Call,
	source gitport.Worktrees,
) worktree.Ownership {
	return ownership{call: call, source: source}
}

func (o ownership) Created() (
	paths []string,
	err error,
) {
	paths, err = o.source.Worktrees(o.call().SpaceID)
	if err != nil {
		return nil, fmt.Errorf("wire: owned worktrees: %w", err)
	}
	return paths, nil
}

func (o ownership) Stored(repo string) (
	paths []string,
	err error,
) {
	paths, err = o.source.Stored(o.call().SpaceID, repo)
	if err != nil {
		return nil, fmt.Errorf("wire: stored worktrees of %s: %w", repo, err)
	}
	return paths, nil
}
