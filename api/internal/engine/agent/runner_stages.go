package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type runnerStages struct {
	losses   *lifecycle.ResumeLosses
	exits    *lifecycle.RunnerExitHandler
	ender    *lifecycle.ProcessEnder
	handover *lifecycle.ProcessHandover
	dirs     *lifecycle.RunnerTmpDirs
	retirer  turnRetirer
}

func newRunnerStages(
	ports Ports,
	root *stages,
) runnerStages {
	live := root.live
	touch := snapshotTouch{root: root}
	dirs := lifecycle.NewRunnerTmpDirs()
	retirer := turnRetirer{ingest: root.ingest.ingest}
	losses := lifecycle.NewResumeLosses(ports.Ledger, live.table, live.conns)
	forget := lifecycle.NewExitForget(injectionRecords{injections: root.promptBasics.injections}, live.surfaces, root.promptBasics.desk)
	reconcile := lifecycle.NewExitReconcile(forget, live.table, ports.Ledger, losses, retirer, touch)
	exits := lifecycle.NewRunnerExitHandler(reconcile, live.table, live.locks, dirs, live.conns)
	return runnerStages{
		losses:   losses,
		exits:    exits,
		ender:    lifecycle.NewProcessEnder(ports.Terminal, live.attached, live.conns, live.table, exits),
		handover: lifecycle.NewProcessHandover(live.conns, live.attached, live.table, exits),
		dirs:     dirs,
		retirer:  retirer,
	}
}
