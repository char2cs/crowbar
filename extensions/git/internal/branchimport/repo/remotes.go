package repo

import (
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Remotes interface {
	RemoteBranches(
		repo string,
		protected []string,
		imported []string,
	) (
		branches []checkout.RemoteBranch,
		err error,
	)
}
