package store

import (
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

type Locks interface {
	SyncProtected(folder site.Folder) error
}
