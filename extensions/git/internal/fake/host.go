package fake

import (
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/event"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/log"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/net"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/script"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
)

const (
	allocatedDir = "allocated"
	homeDir      = "home"
)

type Host struct {
	Clock       *clock.Clock
	Faults      *fault.Fake
	Storage     *storage.Storage
	Folders     *folder.Fake
	Decorations *decoration.Fake
	Constraints *constraint.Fake
	Operations  *operation.Fake
	Threads     *thread.Fake
	Calls       *call.Fake
	Scripted    *script.Fake
	Exec        *process.Exec
	Fs          *fs.Fs
	Net         *net.Net
	Log         *log.Log
	Events      *event.Fake
	Settings    *setting.Fake
	Migration   *migration.Migration
}

func NewHost(root string) *Host {
	faults := fault.NewFaults()
	timeSource := clock.New(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	folders := folder.NewFolders(faults, filepath.Join(root, allocatedDir))
	return &Host{
		Clock:       timeSource,
		Faults:      faults,
		Storage:     storage.NewStorage(faults),
		Folders:     folders,
		Decorations: decoration.NewDecorations(faults),
		Constraints: constraint.NewConstraints(faults),
		Operations:  operation.NewOperations(faults),
		Threads:     thread.NewThreads(faults, folders),
		Calls:       call.NewCalls(faults, timeSource),
		Scripted:    script.NewScripted(faults),
		Exec:        process.NewExec(faults, filepath.Join(root, homeDir)),
		Fs:          fs.NewFs(faults, timeSource),
		Net:         net.NewNet(faults),
		Log:         log.NewLog(),
		Events:      event.NewEvents(faults),
		Settings:    setting.NewSettings(),
		Migration:   migration.NewMigration(faults),
	}
}
