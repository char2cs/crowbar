package haltfix

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func NewStopEnd(
	store *preparefix.FakeLedger,
	live *live.RunnerLive,
	ender *FakeStopEnder,
) *halt.StopEnd {
	runner := halt.NewStopRunner(store, FakeStopTurns{}, &FakeStopMoves{}, ender, thread.NewLiveBackground())
	return halt.NewStopEnd(
		thread.NewLiveParks(), thread.NewLiveLocks(), thread.NewLivePhases(resumefix.FakeSnapshots{}), live,
		halt.NewStopStale(store, live), runner, ender,
	)
}
