package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/handover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

type runnerStages struct {
	losses     runnerdep.Losses
	exits      exit.RunnerExitHandler
	ending     process.Ending
	displacing process.Displacing
	closing    process.Closing
	handover   handover.Handover
	dirs       workdir.RunnerTmpDirs
	retirer    turnRetirer
}

func newRunnerStages(
	ports Ports,
	root *stages,
) runnerStages {
	live := root.live
	touch := relay.NewSnapshotTouch(&root.changes)
	dirs := workdir.NewRunnerTmpDirs()
	retirer := turnRetirer{ingest: root.ingest.exiting}
	losses := resume.NewLosses(ports.Ledger, live.table, live.conns)
	forget := exit.NewForget(relay.NewInjectionRecords(root.promptBasics.injections), live.surfaces, root.promptBasics.desk.ReleaseRunner)
	finalization := exit.NewFinalization(forget, live.table, ports.Ledger, losses, retirer, touch)
	exits := exit.NewRunnerExitHandler(finalization, live.table, live.locks, dirs, live.conns)
	ending, displacing, closing := process.NewEnding(ports.Terminal, live.attached, live.conns, live.table, exits)
	return runnerStages{
		losses:     losses,
		exits:      exits,
		ending:     ending,
		displacing: displacing,
		closing:    closing,
		handover:   handover.New(live.conns, live.attached, live.table, exits),
		dirs:       dirs,
		retirer:    retirer,
	}
}
