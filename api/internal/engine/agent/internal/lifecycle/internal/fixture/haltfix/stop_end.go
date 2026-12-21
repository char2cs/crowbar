package haltfix

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func NewStopEnd(
	store *preparefix.FakeLedger,
	live table.Table[runlive.RunnerExit],
	ender *FakeStopEnder,
) halt.StopEnd {
	runner := halt.NewStopRunner(store, FakeStopTurns{}, &FakeStopMoves{}, ender, presence.NewBackground())
	return halt.NewStopEnd(
		exclusion.NewParks(), exclusion.NewLocks(), progress.NewPhases(resumefix.FakeSnapshots{}), live,
		halt.NewStopStale(store, live), runner, ender,
	)
}
