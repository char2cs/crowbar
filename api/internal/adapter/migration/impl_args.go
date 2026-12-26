package migration

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/pendingplan/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread/move"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/terminal"
)

type ImplArgs struct {
	Spaces    space.Destination
	Folders   folder.Destination
	Threads   thread.Destination
	Pending   pending.Destination
	Drop      drop.Destination
	Terminals terminal.Destination
	Handoff   handoff.Store
	Moves     move.Threads
	Clock     pending.Clock
}
