package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

type Latch interface {
	Lock(folder site.Folder) error
	Unlock(folder site.Folder) error
}
