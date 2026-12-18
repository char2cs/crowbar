package migration

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/move"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/terminal"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/thread"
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
