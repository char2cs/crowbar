package schedule

import (
	badge "github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	port "github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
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
	Threads     thread.Source
	Forge       pr.Forge
	Runner      wiregit.Runner
	Statuses    chip.Statuses
	Decorating  chip.Decorating
	Decorations badge.Decorations
	Marked      badge.Marked
	Storage     badge.Storage
	Logger      port.Logger
}
