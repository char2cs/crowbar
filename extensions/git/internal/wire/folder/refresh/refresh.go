package refresh

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/repo"
)

type Refresh struct {
	Index       store.Index
	Lister      repo.Lister
	Statuses    Statuses
	Decorations Decorations
	Ignores     ignore.Syncer
	Locks       Presenter
	Guard       guard.Locks
	Threads     repo.Threads
	Pulls       Pulls
}
