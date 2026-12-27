package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/drift"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	"github.com/char2cs/crowbar/extensions/git/internal/host/call"
	"github.com/char2cs/crowbar/extensions/git/internal/host/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	alert "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	decorationlock "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/lock"
	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/host/event"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/net"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
	"github.com/char2cs/crowbar/extensions/git/internal/host/random"
	"github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/lockstore"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/markstore"
	reviewstore "github.com/char2cs/crowbar/extensions/git/internal/host/storage/reviewstore"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/rowstore"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

type Set struct {
	Process         spawn.Process
	Clock           port.Clock
	Files           entry.Files
	FolderEditor    FolderEditor
	FolderMover     FolderMover
	FolderReader    folder.Reader
	FolderWriter    folder.Writer
	FolderReviser   folder.Reviser
	Spaces          space.Port
	ThreadEditor    ThreadEditor
	ThreadRelocator ThreadRelocator
	ThreadWriter    thread.Writer
	ThreadReader    thread.Reader
	Operations      operation.Port
	Decorations     decoration.Decorate
	Badges          decorationlock.Badges
	Actions         decorationlock.Actions
	ScheduleDecor   decoration.Schedule
	BranchNotices   notice.Store
	MigrateNotices  alert.MigrateNotices
	DecorationTable surface.Imports
	LockStore       lockstore.Entries
	Marked          markstore.Paths
	MigrateStore    storage.MigrateStore
	ReviewReader    reviewstore.ReviewReader
	ReviewWriter    reviewstore.ReviewWriter
	ScheduleStore   storage.ScheduleStorage
	Pulls           pr.Records
	Seen            drift.Seen
	Settings        setting.Reader
	Logger          log.Writer
	ToolStatus      toolcheck.StatusSink
	Events          event.Emitter
	Errands         errand.Spreader
	Waits           call.Waits
	Constraints     constraint.Rules
	Fetcher         net.Fetcher
	Names           random.Names
	Handoff         migration.Source
	folderImports   folder.Imports
}

func New(host Imports) Set {
	threadWriter, threadReader, threadMover := thread.New(host.Thread)
	return Set{
		Process:         process.New(host.Process),
		Clock:           clock.New(host.Clock),
		Files:           fs.New(host.Fs),
		FolderReader:    folder.NewReader(host.Folder),
		Spaces:          space.New(host.Space),
		ThreadEditor:    ThreadEditor{Reader: threadReader, Writer: threadWriter},
		ThreadRelocator: ThreadRelocator{Reader: threadReader, Mover: threadMover},
		ThreadWriter:    threadWriter,
		ThreadReader:    threadReader,
		Operations:      operation.New(host.Operation),
		Decorations:     decoration.NewDecorate(host.Decoration),
		Badges:          decorationlock.NewBadges(host.Decoration),
		Actions:         decorationlock.NewActions(host.Decoration),
		ScheduleDecor:   decoration.NewSchedule(host.Decoration),
		BranchNotices: storage.NewNotices(host.Storage, decoration.NewBranchOutNotices(host.Decoration).Set, func(id string) error {
			_, err := threadReader.Get(id)
			return err
		}),
		MigrateNotices:  decoration.NewMigrateNotices(host.Decoration),
		DecorationTable: host.Decoration,
		LockStore:       lockstore.New(host.Storage),
		Marked:          markstore.New(host.Storage),
		MigrateStore:    storage.NewMigrateStore(host.Storage),
		ReviewReader:    storage.NewReviewReader(host.Storage),
		ReviewWriter:    storage.NewReviewWriter(host.Storage),
		ScheduleStore:   storage.NewScheduleStorage(host.Storage),
		Pulls:           rowstore.NewRecords(host.Storage),
		Seen:            rowstore.NewMarks(host.Storage),
		Settings:        setting.New(host.Setting),
		Logger:          log.NewWriter(host.Log),
		ToolStatus:      log.NewStatusSink(host.Log),
		Events:          event.New(host.Event),
		Errands:         event.NewSpreader(host.Event),
		Waits:           call.New(host.Call),
		Constraints:     constraint.New(host.Constraint),
		Fetcher:         net.New(host.Net),
		Names:           random.New(host.Random),
		Handoff:         migration.New(host.Migration),
		folderImports:   host.Folder,
	}
}

func (s Set) Observe(observer folder.Observer) Set {
	return s.WithFolders(folder.New(s.folderImports, observer))
}

func (s Set) WithFolders(
	reader folder.Reader,
	writer folder.Writer,
	reviser folder.Reviser,
) Set {
	s.FolderReader, s.FolderWriter, s.FolderReviser = reader, writer, reviser
	s.FolderEditor = FolderEditor{Reader: reader, Writer: writer, Reviser: reviser}
	s.FolderMover = FolderMover{Reader: reader, Reviser: reviser}
	return s
}
