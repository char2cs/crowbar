package watch

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	modeltermwait "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store/runstate"
)

type SnapshotStages struct {
	Threads store.Threads
	Changes store.Changes
}

func NewSnapshotStages(
	base int64,
	records store.Records,
	views runstate.Views,
	phases runstate.Phases,
	termwait modeltermwait.Watcher,
	runners runstate.Runners,
	attached binding.Attached[*spawn.AliasDescriptor],
	announce func(snapshot.Announcement),
) SnapshotStages {
	threads, changes := store.NewThreads(
		base,
		records,
		views,
		runstate.Runtime{
			Phases:    phases,
			Waits:     terminalWaits{termwait: termwait},
			Runners:   runners,
			Terminals: screen.NewTerminalAttached(attached),
		},
		announce,
	)
	return SnapshotStages{Threads: threads, Changes: changes}
}
