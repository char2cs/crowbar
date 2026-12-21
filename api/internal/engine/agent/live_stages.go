package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type liveStages struct {
	table      table.Table[runlive.RunnerExit]
	conns      registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	attached   binding.Attached[*spawn.AliasDescriptor]
	surfaces   presence.Surfaces
	locks      exclusion.Locks
	parks      exclusion.Parks
	holds      lease.Holds
	phases     progress.Phases
	background presence.Background
	running    presence.Running
}

func newLiveStages(
	touch progress.Snapshots,
) liveStages {
	locks := exclusion.NewLocks()
	parks := exclusion.NewParks()
	return liveStages{
		table:      table.NewTable[runlive.RunnerExit](),
		conns:      registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](),
		attached:   binding.NewAttached[*spawn.AliasDescriptor](),
		surfaces:   presence.NewSurfaces(),
		locks:      locks,
		parks:      parks,
		holds:      lease.NewHolds(locks, parks),
		phases:     progress.NewPhases(touch),
		background: presence.NewBackground(),
		running:    presence.NewRunning(),
	}
}
