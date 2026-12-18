package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type NativeDetach struct {
	live      *RunnerLive
	attached  *thread.LiveAttached[*spawn.AliasDescriptor]
	surfaces  *thread.LiveSurfaces
	running   *thread.LiveRunning
	phases    *thread.LivePhases
	terminal  port.Terminal
	transport NativeViewTransport
	watch     *ApiserveWatch
	handover  *ProcessHandover
	exits     RunnerExits
}

func NewNativeDetach(
	live *RunnerLive,
	attached *thread.LiveAttached[*spawn.AliasDescriptor],
	surfaces *thread.LiveSurfaces,
	running *thread.LiveRunning,
	phases *thread.LivePhases,
	terminal port.Terminal,
	transport NativeViewTransport,
	watch *ApiserveWatch,
	handover *ProcessHandover,
	exits RunnerExits,
) *NativeDetach {
	return &NativeDetach{
		live: live, attached: attached, surfaces: surfaces, running: running, phases: phases, terminal: terminal,
		transport: transport, watch: watch, handover: handover, exits: exits,
	}
}

func (d *NativeDetach) Detach(
	ctx context.Context,
	hold *thread.LiveHold,
	runner session.Runner,
	view thread.LiveAttachedView[*spawn.AliasDescriptor],
) error {
	threadID := runner.CurrentChatID
	if err := d.running.RequireIdle(threadID); err != nil {
		return fmt.Errorf("lifecycle: hide native view: %w", err)
	}
	ctx = context.WithoutCancel(ctx)
	defer d.phases.Enter(ctx, threadID, thread.PhaseSwitching)()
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
	d.surfaces.Set(runner.ID, session.SurfaceChat)
	d.watchOrExit(ctx, runner, view)
	return nil
}

func (d *NativeDetach) endView(
	ctx context.Context,
	runnerID string,
	view thread.LiveAttachedView[*spawn.AliasDescriptor],
) {
	err := d.terminal.TerminateGraceful(ctx, view.TerminalSessionID)
	if err != nil && !errors.Is(err, port.ErrTerminalSessionNotFound) {
		slog.WarnContext(ctx, "lifecycle: hide native view: terminate native view (best-effort, continuing)",
			"runner_id", runnerID, "terminal_session_id", view.TerminalSessionID, "err", err)
	}
}

func (d *NativeDetach) reconnect(
	ctx context.Context,
	runner session.Runner,
	view thread.LiveAttachedView[*spawn.AliasDescriptor],
) {
	_, err := d.transport.ForSurface(ctx, runner.ID, view.Agent, view.Template, "", "")
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: hide native view: re-establish the api session",
			"runner_id", runner.ID, "err", err)
	}
}

func (d *NativeDetach) watchOrExit(
	ctx context.Context,
	runner session.Runner,
	view thread.LiveAttachedView[*spawn.AliasDescriptor],
) {
	if runner.TerminalSession != "" {
		return
	}
	onExit := d.exits.OnExit(view.Template.CrowbarHome, runner.ID, view.Template.Tmp, ResumeWatch{})
	watched := d.watch.Exit(runner.ID, func(lost string) {
		if lost != "" {
			d.live.NoteCause(runner.ID, lost)
		}
		onExit(0, "")
	})
	if !watched {
		d.handover.ExitUnlessAnother(ctx, runner.ID)
	}
}
