package branchimport

import "github.com/char2cs/crowbar/extensions/git/internal/worktree"

type Remotes interface {
	RemoteBranches(
		repo string,
		protected []string,
		imported []string,
	) (
		branches []worktree.RemoteBranch,
		err error,
	)
}
