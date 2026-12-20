package toggle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
)

type Switch interface {
	Lock(folder site.Folder) error
	Unlock(folder site.Folder) error
}
