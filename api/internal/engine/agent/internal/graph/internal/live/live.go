package live

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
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

type Live struct {
	Table      table.Table[runnerexit.Exit]
	Conns      registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	Attached   binding.Attached[*spawn.AliasDescriptor]
	Surfaces   presence.Surfaces
	Locks      exclusion.Locks
	Parks      exclusion.Parks
	Holds      lease.Holds
	Phases     progress.Phases
	Background presence.Background
	Running    presence.Running
}

func NewLive(
	touch progress.Snapshots,
) Live {
	locks := exclusion.NewLocks()
	parks := exclusion.NewParks()
	return Live{
		Table:      table.NewTable[runnerexit.Exit](),
		Conns:      registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](),
		Attached:   binding.NewAttached[*spawn.AliasDescriptor](),
		Surfaces:   presence.NewSurfaces(),
		Locks:      locks,
		Parks:      parks,
		Holds:      lease.NewHolds(locks, parks),
		Phases:     progress.NewPhases(touch),
		Background: presence.NewBackground(),
		Running:    presence.NewRunning(),
	}
}
