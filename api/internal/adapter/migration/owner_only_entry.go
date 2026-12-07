package migration

import "io/fs"

type ownerOnlyEntry struct {
	rel  string
	perm fs.FileMode
}
