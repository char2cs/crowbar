package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/drift"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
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
	kv "github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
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
	FolderEditor    host.FolderEditor
	FolderMover     host.FolderMover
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
	Checkouts       note.Book
	Pulls           pr.Records
	Seen            drift.Seen
	Settings        setting.Reader
	Logger          log.Writer
	ToolFacts       toolcheck.FactSink
	Events          event.Emitter
	Errands         errand.Spreader
	Waits           call.Waits
	Constraints     constraint.Rules
	Fetcher         net.Fetcher
	Names           random.Names
	Handoff         migration.Source
	folderImports   folder.Imports
}

func New(imports host.Imports) Set {
	threadWriter, threadReader, threadMover := thread.New(imports.Thread)
	return Set{
		Process:         process.New(imports.Process),
		Clock:           clock.New(imports.Clock),
		Files:           fs.New(imports.Fs),
		FolderReader:    folder.NewReader(imports.Folder),
		Spaces:          space.New(imports.Space),
		ThreadEditor:    ThreadEditor{Reader: threadReader, Writer: threadWriter},
		ThreadRelocator: ThreadRelocator{Reader: threadReader, Mover: threadMover},
		ThreadWriter:    threadWriter,
		ThreadReader:    threadReader,
		Operations:      operation.New(imports.Operation),
		Decorations:     decoration.NewDecorate(imports.Decoration),
		Badges:          decorationlock.NewBadges(imports.Decoration),
		Actions:         decorationlock.NewActions(imports.Decoration),
		ScheduleDecor:   decoration.NewSchedule(imports.Decoration),
		BranchNotices: storage.NewNotices(imports.Storage, decoration.NewBranchOutNotices(imports.Decoration).Set, func(id string) error {
			_, err := threadReader.Get(id)
			return err
		}),
		MigrateNotices:  decoration.NewMigrateNotices(imports.Decoration),
		DecorationTable: imports.Decoration,
		LockStore:       lockstore.New(imports.Storage),
		Marked:          markstore.New(imports.Storage),
		MigrateStore:    storage.NewMigrateStore(imports.Storage),
		ReviewReader:    storage.NewReviewReader(imports.Storage),
		ReviewWriter:    storage.NewReviewWriter(imports.Storage),
		ScheduleStore:   storage.NewScheduleStorage(imports.Storage),
		Checkouts:       note.New(kv.New(imports.Storage)),
		Pulls:           rowstore.NewRecords(imports.Storage),
		Seen:            rowstore.NewMarks(imports.Storage),
		Settings:        setting.New(imports.Setting),
		Logger:          log.NewWriter(imports.Log),
		ToolFacts:       log.NewFactSink(imports.Log),
		Events:          event.New(imports.Event),
		Errands:         event.NewSpreader(imports.Event),
		Waits:           call.New(imports.Call),
		Constraints:     constraint.New(imports.Constraint),
		Fetcher:         net.New(imports.Net),
		Names:           random.New(imports.Random),
		Handoff:         migration.New(imports.Migration),
		folderImports:   imports.Folder,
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
	s.FolderEditor = host.FolderEditor{Reader: reader, Writer: writer, Reviser: reviser}
	s.FolderMover = host.FolderMover{Reader: reader, Reviser: reviser}
	return s
}
