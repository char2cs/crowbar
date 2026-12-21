package attachment

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type detaching struct {
	live              table.Table[runlive.RunnerExit]
	attached          binding.Attached[*spawn.AliasDescriptor]
	surfaces          presence.Surfaces
	running           presence.Running
	phases            progress.Phases
	terminal          port.Terminal
	forSurface        func(ctx context.Context, runnerID string, d *spawn.AliasDescriptor, tctx template.Values, resumeContext, storedSurface string) (attachArgv []string, err error)
	watchExit         func(runnerID string, onExit func(lost string)) bool
	exitUnlessAnother func(ctx context.Context, runnerID string)
	exits             runnerdep.RunnerExits
}

func NewDetach(
	live table.Table[runlive.RunnerExit],
	attached binding.Attached[*spawn.AliasDescriptor],
	surfaces presence.Surfaces,
	running presence.Running,
	phases progress.Phases,
	terminal port.Terminal,
	forSurface func(ctx context.Context, runnerID string, d *spawn.AliasDescriptor, tctx template.Values, resumeContext, storedSurface string) (attachArgv []string, err error),
	watchExit func(runnerID string, onExit func(lost string)) bool,
	exitUnlessAnother func(ctx context.Context, runnerID string),
	exits runnerdep.RunnerExits,
) Detach {
	return &detaching{
		live: live, attached: attached, surfaces: surfaces, running: running, phases: phases, terminal: terminal,
		forSurface: forSurface, watchExit: watchExit, exitUnlessAnother: exitUnlessAnother, exits: exits,
	}
}

func (d *detaching) Detach(
	ctx context.Context,
	hold lease.Hold,
	runner model.Runner,
	view binding.AttachedView[*spawn.AliasDescriptor],
) error {
	threadID := runner.CurrentChatID
	if err := presence.RequireIdle(d.running, threadID); err != nil {
		return fmt.Errorf("lifecycle: hide native view: %w", err)
	}
	ctx = context.WithoutCancel(ctx)
	defer d.phases.Enter(ctx, threadID, model.PhaseSwitching)()
	d.attached.Drop(runner.ID)
	err := hold.Outside(ctx, func() error {
		d.endView(ctx, runner.ID, view)
		return nil
	})
	if err != nil {
		return fmt.Errorf("lifecycle: hide native view: %w", err)
	}
	if current, live := d.live.Unending(runner.ID); !live || current.CurrentChatID != threadID {
		return nil
	}
	d.reconnect(ctx, runner, view)
	d.surfaces.Set(runner.ID, model.SurfaceChat)
	d.watchOrExit(ctx, runner, view)
	return nil
}

func (d *detaching) endView(
	ctx context.Context,
	runnerID string,
	view binding.AttachedView[*spawn.AliasDescriptor],
) {
	err := d.terminal.TerminateGraceful(ctx, view.TerminalSessionID)
	if err != nil && !errors.Is(err, port.ErrTerminalSessionNotFound) {
		slog.WarnContext(ctx, "lifecycle: hide native view: terminate native view (best-effort, continuing)",
			"runner_id", runnerID, "terminal_session_id", view.TerminalSessionID, "err", err)
	}
}

func (d *detaching) reconnect(
	ctx context.Context,
	runner model.Runner,
	view binding.AttachedView[*spawn.AliasDescriptor],
) {
	_, err := d.forSurface(ctx, runner.ID, view.Agent, view.Template, "", "")
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: hide native view: re-establish the api session",
			"runner_id", runner.ID, "err", err)
	}
}

func (d *detaching) watchOrExit(
	ctx context.Context,
	runner model.Runner,
	view binding.AttachedView[*spawn.AliasDescriptor],
) {
	if runner.TerminalSession != "" {
		return
	}
	onExit := d.exits.OnExit(view.Template.CrowbarHome, runner.ID, view.Template.Tmp, runlive.ResumeWatch{})
	watched := d.watchExit(runner.ID, func(lost string) {
		if lost != "" {
			d.live.NoteCause(runner.ID, lost)
		}
		onExit(0, "")
	})
	if !watched {
		d.exitUnlessAnother(ctx, runner.ID)
	}
}
