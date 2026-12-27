package drift

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
)

type Tracker interface {
	Moved(
		repository owner.Member,
		tree []owner.Member,
		worktrees []repo.Worktree,
	) (
		keys []string,
		err error,
	)
}
