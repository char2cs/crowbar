package refresh

import (
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

type Presenter interface {
	SyncUnprotected(folder site.Folder) error
}
