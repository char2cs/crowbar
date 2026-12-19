package refresh

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type Presenter interface {
	SyncUnprotected(folder lock.Folder) error
}
