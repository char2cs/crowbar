package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

type Sync interface {
	SyncProtected(folder site.Folder) error
	SyncUnprotected(folder site.Folder) error
}
