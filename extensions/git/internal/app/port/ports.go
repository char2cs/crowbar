package port

import (
	cliclock "github.com/char2cs/crowbar/extensions/git/internal/cli/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/host/call"
	"github.com/char2cs/crowbar/extensions/git/internal/host/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/host/event"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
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

type Ports struct {
	Process         spawn.Process
	Clock           cliclock.Clock
	Files           entry.Files
	Folders         *folder.Port
	Spaces          *space.Port
	Threads         *thread.Port
	Operations      *operation.Port
	Decorations     decoration.Decorate
	Badges          decoration.Badges
	Actions         decoration.Actions
	ScheduleDecor   decoration.Schedule
	BranchNotices   alert.BranchOutNotices
	MigrateNotices  alert.MigrateNotices
	DecorationTable surface.Imports
	LockStore       storage.LockStore
	Marked          storage.Marked
	MigrateStore    storage.MigrateStore
	ReviewReader    storage.ReviewReader
	ReviewWriter    storage.ReviewWriter
	ScheduleStore   storage.ScheduleStorage
	Settings        setting.Reader
	Logger          log.Writer
	Events          event.Emitter
	Waits           call.Waits
	Constraints     constraint.Rules
	Fetcher         net.Fetcher
	Names           *random.Names
	Handoff         *migration.Source
}

func New(host Imports) Ports {
	return Ports{
		Process:         process.New(host.Process),
		Clock:           clock.New(host.Clock),
		Files:           fs.New(host.Fs),
		Folders:         folder.New(host.Folder),
		Spaces:          space.New(host.Space),
		Threads:         thread.New(host.Thread),
		Operations:      operation.New(host.Operation),
		Decorations:     decoration.NewDecorate(host.Decoration),
		Badges:          decoration.NewBadges(host.Decoration),
		Actions:         decoration.NewActions(host.Decoration),
		ScheduleDecor:   decoration.NewSchedule(host.Decoration),
		BranchNotices:   alert.NewBranchOutNotices(host.Decoration),
		MigrateNotices:  alert.NewMigrateNotices(host.Decoration),
		DecorationTable: host.Decoration,
		LockStore:       storage.NewLockStore(host.Storage),
		Marked:          storage.NewMarked(host.Storage),
		MigrateStore:    storage.NewMigrateStore(host.Storage),
		ReviewReader:    storage.NewReviewReader(host.Storage),
		ReviewWriter:    storage.NewReviewWriter(host.Storage),
		ScheduleStore:   storage.NewScheduleStorage(host.Storage),
		Settings:        setting.New(host.Setting),
		Logger:          log.NewWriter(host.Log),
		Events:          event.New(host.Event),
		Waits:           call.New(host.Call),
		Constraints:     constraint.New(host.Constraint),
		Fetcher:         net.New(host.Net),
		Names:           random.New(host.Random),
		Handoff:         migration.New(host.Migration),
	}
}
