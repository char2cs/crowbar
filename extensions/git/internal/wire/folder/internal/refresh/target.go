package refresh

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Target struct {
	Space  string
	Stored store.Stored
	Owner  owner.Owner
	Path   string
}
