package narrow

import (
	"io/fs"
)

type walkEntry struct {
	Rel  string
	perm fs.FileMode
}
