package refresh

import (
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/exclusion"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
)

type Refreshing struct {
	Index       store.Index
	Lister      repo.Lister
	Statuses    Statuses
	Decorations Decorations
	Ignores     exclusion.Ignores
	Locks       Presenter
	Threads     repo.Threads
	Pulls       Pulls
}
