package repoimport

import "github.com/char2cs/crowbar/extensions/git/internal/worktree"

type Lister interface {
	List(repo string) (
		entries []worktree.Entry,
		err error,
	)
}
