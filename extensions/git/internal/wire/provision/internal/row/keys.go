package row

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type Keys interface {
	Parse(key string) (
		owner provision.Owner,
		found bool,
	)
	Worktree(
		root string,
		path string,
	) string
}
