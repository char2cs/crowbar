package migration

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/spaceplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/terminal"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threadplan"
)

type (
	DropSession    = drop.Session
	FolderSession  = folder.Session
	FolderThread   = folder.Thread
	FolderWrite    = folder.Write
	HandoffStore   = handoff.Store
	PendingSession = pending.Session
	SpaceSession   = spaceplan.Session
	TerminalRecord = terminal.Record
	TerminalWriter = terminal.Writer
	ThreadRecord   = threadplan.Record
	ThreadSession  = thread.Session
	ThreadWrite    = threadplan.Write
)
