package refresh

import (
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

type Presenter interface {
	SyncProtected(folder site.Folder) error
	SyncUnprotected(folder site.Folder) error
}
