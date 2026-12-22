package live

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/handover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

func NewNativeView(
	running Live,
	handover handover.Handover,
	exits runnerdep.Exits,
	terminal terminalport.Host,
	bin env.BinPath,
	history ledgerport.Ledger,
	getRecord func(
		ctx context.Context,
		id string,
	) (
		record.Record,
		error,
	),
	attachArgv func(
		d *spawn.AliasDescriptor,
		tctx template.Values,
	) []string,
	forSurface func(
		ctx context.Context,
		runnerID string,
		d *spawn.AliasDescriptor,
		tctx template.Values,
		resumeContext string,
		storedSurface string,
	) (
		attachArgv []string,
		err error,
	),
	watchExit func(
		runnerID string,
		onExit func(
			lost string,
		),
	) bool,
	touch progress.Snapshots,
) native.View {
	attach := attachment.NewAttach(attachment.AttachDeps{
		Conns:             running.Conns,
		Attached:          running.Attached,
		Surfaces:          running.Surfaces,
		Running:           running.Running,
		Terminal:          terminal,
		Bin:               bin,
		Ledger:            history,
		GetRecord:         getRecord,
		AttachArgv:        attachArgv,
		HandOver:          handover.HandOver,
		ExitUnlessAnother: handover.ExitUnlessAnother,
		Touch:             touch,
	})
	detach := attachment.NewDetach(attachment.DetachDeps{
		Live:              running.Table,
		Attached:          running.Attached,
		Surfaces:          running.Surfaces,
		Running:           running.Running,
		Phases:            running.Phases,
		Terminal:          terminal,
		ForSurface:        forSurface,
		WatchExit:         watchExit,
		ExitUnlessAnother: handover.ExitUnlessAnother,
		Exits:             exits,
	})
	return native.NewView(running.Holds, running.Table, running.Attached, running.Background, handover.ExitUnlessAnother, attach.Attach, detach.Detach)
}
