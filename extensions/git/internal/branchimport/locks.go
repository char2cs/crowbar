package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type Locks interface {
	Lock(folder lock.Folder) error
}
