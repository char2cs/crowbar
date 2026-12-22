package migration

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/pendingplan/pending"
	folderplanthread "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread"
	internalterminal "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/terminal"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type (
	DropSession    = drop.Session
	FolderSession  = folderplan.Session
	FolderThread   = intake.Minted
	FolderWrite    = intake.Write
	HandoffStore   = handoff.Store
	PendingSession = pending.Session
	SpaceSession   = placement.Session
	TerminalRecord = terminal.Record
	TerminalWriter = internalterminal.Writer
	ThreadRecord   = thread.Record
	ThreadSession  = folderplanthread.Session
	ThreadWrite    = intake.ThreadWrite
)
