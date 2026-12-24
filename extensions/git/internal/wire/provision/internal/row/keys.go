package row

import (
	lineage "github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type Keys interface {
	Parse(key string) (
		owner lineage.Owner,
		found bool,
	)
	Placed(
		key string,
		path *string,
	) (
		owner lineage.Owner,
		found bool,
	)
	Worktree(
		root string,
		path string,
	) string
}
