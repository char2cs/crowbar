package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
)

type runnerStages struct {
	losses   *resume.Losses
	exits    *exit.RunnerExitHandler
	ender    *process.Ender
	handover *process.Handover
	dirs     *workdir.RunnerTmpDirs
	retirer  turnRetirer
}

func newRunnerStages(
	ports Ports,
	root *stages,
) runnerStages {
	live := root.live
	touch := snapshotTouch{root: root}
	dirs := workdir.NewRunnerTmpDirs()
	retirer := turnRetirer{ingest: root.ingest.ingest}
	losses := resume.NewLosses(ports.Ledger, live.table, live.conns)
	forget := exit.NewForget(injectionRecords{injections: root.promptBasics.injections}, live.surfaces, root.promptBasics.desk)
	reconcile := exit.NewReconcile(forget, live.table, ports.Ledger, losses, retirer, touch)
	exits := exit.NewRunnerExitHandler(reconcile, live.table, live.locks, dirs, live.conns)
	return runnerStages{
		losses:   losses,
		exits:    exits,
		ender:    process.NewEnder(ports.Terminal, live.attached, live.conns, live.table, exits),
		handover: process.NewHandover(live.conns, live.attached, live.table, exits),
		dirs:     dirs,
		retirer:  retirer,
	}
}
