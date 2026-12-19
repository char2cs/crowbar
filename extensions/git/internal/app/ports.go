package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/host/call"
	"github.com/char2cs/crowbar/extensions/git/internal/host/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/event"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/net"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
	"github.com/char2cs/crowbar/extensions/git/internal/host/random"
	"github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type folderEditor struct {
	folder.Reader
	folder.Writer
}

type folderMover struct {
	folder.Reader
	folder.Reviser
}

type threadEditor struct {
	thread.Reader
	thread.Writer
}

type threadRelocator struct {
	thread.Reader
	thread.Mover
}

type ports struct {
	process         cli.Process
	clock           cli.Clock
	files           fs.Files
	folderEditor    folderEditor
	folderMover     folderMover
	folderReader    folder.Reader
	folderWriter    folder.Writer
	folderReviser   folder.Reviser
	spaces          *space.Port
	threadEditor    threadEditor
	threadRelocator threadRelocator
	threadWriter    thread.Writer
	threadReader    thread.Reader
	threadMover     thread.Mover
	operations      *operation.Port
	decorations     decoration.Decorate
	badges          decoration.Badges
	actions         decoration.Actions
	scheduleDecor   decoration.Schedule
	branchNotices   decoration.BranchOutNotices
	migrateNotices  decoration.MigrateNotices
	decorationTable decoration.Imports
	lockStore       storage.LockStore
	marked          storage.Marked
	migrateStore    storage.MigrateStore
	reviewReader    storage.ReviewReader
	reviewWriter    storage.ReviewWriter
	scheduleStore   storage.ScheduleStorage
	settings        setting.Reader
	logger          log.Writer
	events          event.Emitter
	waits           call.Waits
	constraints     constraint.Rules
	fetcher         net.Fetcher
	names           *random.Names
	handoff         *migration.Source
}

func newPorts(host Imports) ports {
	folderReader, folderWriter, folderReviser := folder.New(host.Folder)
	threadWriter, threadReader, threadMover := thread.New(host.Thread)
	return ports{
		folderEditor:    folderEditor{Reader: folderReader, Writer: folderWriter},
		folderMover:     folderMover{Reader: folderReader, Reviser: folderReviser},
		threadEditor:    threadEditor{Reader: threadReader, Writer: threadWriter},
		threadRelocator: threadRelocator{Reader: threadReader, Mover: threadMover},
		process:         process.New(host.Process),
		clock:           clock.New(host.Clock),
		files:           fs.New(host.Fs),
		folderReader:    folderReader,
		folderWriter:    folderWriter,
		folderReviser:   folderReviser,
		spaces:          space.New(host.Space),
		threadWriter:    threadWriter,
		threadReader:    threadReader,
		threadMover:     threadMover,
		operations:      operation.New(host.Operation),
		decorations:     decoration.NewDecorate(host.Decoration),
		badges:          decoration.NewBadges(host.Decoration),
		actions:         decoration.NewActions(host.Decoration),
		scheduleDecor:   decoration.NewSchedule(host.Decoration),
		branchNotices:   decoration.NewBranchOutNotices(host.Decoration),
		migrateNotices:  decoration.NewMigrateNotices(host.Decoration),
		decorationTable: host.Decoration,
		lockStore:       storage.NewLockStore(host.Storage),
		marked:          storage.NewMarked(host.Storage),
		migrateStore:    storage.NewMigrateStore(host.Storage),
		reviewReader:    storage.NewReviewReader(host.Storage),
		reviewWriter:    storage.NewReviewWriter(host.Storage),
		scheduleStore:   storage.NewScheduleStorage(host.Storage),
		settings:        setting.New(host.Setting),
		logger:          log.NewWriter(host.Log),
		events:          event.New(host.Event),
		waits:           call.New(host.Call),
		constraints:     constraint.New(host.Constraint),
		fetcher:         net.New(host.Net),
		names:           random.New(host.Random),
		handoff:         migration.New(host.Migration),
	}
}
