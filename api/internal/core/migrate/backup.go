package migrate

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/archive"
)

func SameInBackup(
	path string,
	root string,
	rels []string,
) (
	map[string]bool,
	error,
) {
	return archive.SameInBackup(path, root, rels)
}
