package haltfix

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
)

func NewStopEnd(
	store *preparefix.FakeLedger,
	live *live.RunnerLive,
	ender *FakeStopEnder,
) halt.StopEnd {
	runner := halt.NewStopRunner(store, FakeStopTurns{}, &FakeStopMoves{}, ender, presence.NewBackground())
	return halt.NewStopEnd(
		lease.NewParks(), lease.NewLocks(), progress.NewPhases(resumefix.FakeSnapshots{}), live,
		halt.NewStopStale(store, live), runner, ender,
	)
}
