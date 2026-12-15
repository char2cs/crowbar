package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

type Ports struct {
	Folders     Folders
	Lister      Lister
	Locks       Checker
	Threads     Threads
	Forge       schedule.Forge
	Runner      wiregit.Runner
	Statuses    Statuses
	Decorating  Decorating
	Decorations schedule.Decorations
	Marked      schedule.Marked
	Storage     schedule.Storage
	Logger      schedule.Logger
}
