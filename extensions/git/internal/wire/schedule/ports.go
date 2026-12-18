package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/chip"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/thread"
)

type Ports struct {
	Folders     row.Folders
	Lister      row.Lister
	Locks       remote.Checker
	Threads     thread.Threads
	Forge       schedule.Forge
	Runner      wiregit.Runner
	Statuses    chip.Statuses
	Decorating  chip.Decorating
	Decorations schedule.Decorations
	Marked      schedule.Marked
	Storage     schedule.Storage
	Logger      schedule.Logger
}
