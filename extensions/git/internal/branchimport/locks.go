package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

type Locks interface {
	Lock(folder site.Folder) error
}
