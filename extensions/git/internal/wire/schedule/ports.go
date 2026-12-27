package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	badge "github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	port "github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/thread"
)

type Ports struct {
	Folders     row.Folders
	Lister      row.Lister
	Locks       Locks
	Threads     thread.Source
	Forge       pr.Forge
	Pulls       pr.Records
	Runner      wiregit.Runner
	Decorations badge.Decorations
	Marked      badge.Marked
	Storage     badge.Storage
	Errands     errand.Spreader
	Logger      port.Logger
}
