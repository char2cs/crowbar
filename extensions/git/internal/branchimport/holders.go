package branchimport

import "github.com/char2cs/crowbar/extensions/git/internal/worktree"

type Holders interface {
	ResolveHolder(
		repo string,
		branch string,
	) (
		holder worktree.Holder,
		err error,
	)
}
