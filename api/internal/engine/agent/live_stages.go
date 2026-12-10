package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type liveStages struct {
	table      *lifecycle.RunnerLive
	conns      *lifecycle.RunnerConns
	attached   *thread.LiveAttached[*spawn.AliasDescriptor]
	surfaces   *thread.LiveSurfaces
	locks      *thread.LiveLocks
	parks      *thread.LiveParks
	holds      *thread.LiveHolds
	phases     *thread.LivePhases
	background *thread.LiveBackground
	running    *thread.LiveRunning
}

func newLiveStages(
	touch thread.LiveSnapshots,
) liveStages {
	locks := thread.NewLiveLocks()
	parks := thread.NewLiveParks()
	return liveStages{
		table:      thread.NewLiveTable[lifecycle.RunnerExit](),
		conns:      thread.NewLiveConns[*protocol.APIConn, *spawn.AliasDescriptor](),
		attached:   thread.NewLiveAttached[*spawn.AliasDescriptor](),
		surfaces:   thread.NewLiveSurfaces(),
		locks:      locks,
		parks:      parks,
		holds:      thread.NewLiveHolds(locks, parks),
		phases:     thread.NewLivePhases(touch),
		background: thread.NewLiveBackground(),
		running:    thread.NewLiveRunning(),
	}
}
