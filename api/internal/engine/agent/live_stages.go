package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	threadattached "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
	threadbackground "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	threadrunning "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/running"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/surface"
	threadtable "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type liveStages struct {
	table      *lifecycle.RunnerLive
	conns      *lifecycle.RunnerConns
	attached   *threadattached.Attached[*spawn.AliasDescriptor]
	surfaces   *surface.Surfaces
	locks      *hold.Locks
	parks      *hold.Parks
	holds      *hold.Holds
	phases     *phase.Phases
	background *threadbackground.Background
	running    *threadrunning.Running
}

func newLiveStages(
	touch phase.Snapshots,
) liveStages {
	locks := hold.NewLocks()
	parks := hold.NewParks()
	return liveStages{
		table:      threadtable.NewTable[lifecycle.RunnerExit](),
		conns:      conn.NewConns[*protocol.APIConn, *spawn.AliasDescriptor](),
		attached:   threadattached.NewAttached[*spawn.AliasDescriptor](),
		surfaces:   surface.NewSurfaces(),
		locks:      locks,
		parks:      parks,
		holds:      hold.NewHolds(locks, parks),
		phases:     phase.NewPhases(touch),
		background: threadbackground.NewBackground(),
		running:    threadrunning.NewRunning(),
	}
}
