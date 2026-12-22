package runner

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/handover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type Runner struct {
	Losses     runnerdep.Losses
	Exits      exit.RunnerExitHandler
	Ending     process.Ending
	Displacing process.Displacing
	Closing    process.Closing
	Handover   handover.Handover
	Dirs       workdir.RunnerTmpDirs
	Retirer    runnerdep.TurnRetirer
}

func NewRunner(
	ingest intake.Exiting,
	history ledgerport.Ledger,
	live table.Table[runnerexit.Exit],
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	attached binding.Attached[*spawn.AliasDescriptor],
	surfaces presence.Surfaces,
	locks exclusion.Locks,
	terminal terminalport.Host,
	injections supplier.Injections,
	releaseRunner func(
		runnerID string,
	),
	touch progress.Snapshots,
) Runner {
	dirs := workdir.NewRunnerTmpDirs()
	retirer := NewTurnRetirer(ingest)
	losses := resume.NewLosses(history, live, conns)
	forget := exit.NewForget(injections, surfaces, releaseRunner)
	finalization := exit.NewFinalization(forget, live, history, losses, retirer, touch)
	exits := exit.NewRunnerExitHandler(finalization, live, locks, dirs, conns)
	ending, displacing, closing := process.NewEnding(terminal, attached, conns, live, exits)
	return Runner{
		Losses:     losses,
		Exits:      exits,
		Ending:     ending,
		Displacing: displacing,
		Closing:    closing,
		Handover:   handover.New(conns, attached, live, exits),
		Dirs:       dirs,
		Retirer:    retirer,
	}
}
