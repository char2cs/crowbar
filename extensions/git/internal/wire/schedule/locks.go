package schedule

import (
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/remote"
)

type Locks interface {
	remote.Checker
	SyncProtected(folder site.Folder) error
}
