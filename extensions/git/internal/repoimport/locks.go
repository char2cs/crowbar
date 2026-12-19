package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type Locks interface {
	SyncProtected(folder lock.Folder) error
}
