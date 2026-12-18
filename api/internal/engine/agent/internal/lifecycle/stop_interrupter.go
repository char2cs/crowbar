package lifecycle

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const interruptEvent = "interrupt"

type StopInterrupter struct {
	conns       *RunnerConns
	descriptors SpawnDescriptors
	calls       CapabilitiesCalls
	terminal    port.Terminal
	screens     StopScreens
}

func NewStopInterrupter(
	conns *RunnerConns,
	descriptors SpawnDescriptors,
	calls CapabilitiesCalls,
	terminal port.Terminal,
	screens StopScreens,
) *StopInterrupter {
	return &StopInterrupter{conns: conns, descriptors: descriptors, calls: calls, terminal: terminal, screens: screens}
}

func (i *StopInterrupter) For(
	ctx context.Context,
	runner session.Runner,
) func(context.Context) {
	conn, viaAPI := i.conns.Get(runner.ID)
	if !viaAPI && runner.TerminalSession == "" {
		return nil
	}
	d, err := i.descriptors.Get(ctx, runner.ProviderID)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: interrupt turn: resolve descriptor (falling back to a full stop)",
			"runner_id", runner.ID, "err", err)
		return nil
	}
	if !viaAPI {
		return i.typed(runner, d)
	}
	return i.api(conn, runner, d)
}

func (i *StopInterrupter) api(
	conn *RunnerConn,
	runner session.Runner,
	d *spawn.AliasDescriptor,
) func(context.Context) {
	wire, _, ok := i.calls.OutboundCall(d, interruptEvent, nil)
	if !ok || wire == promptWire {
		return nil
	}
	return func(ctx context.Context) {
		if err := conn.Driver.Send(ctx, interruptEvent, nil); err != nil {
			slog.WarnContext(ctx, "lifecycle: interrupt turn: send", "runner_id", runner.ID, "err", err)
		}
	}
}

func (i *StopInterrupter) typed(
	runner session.Runner,
	d *spawn.AliasDescriptor,
) func(context.Context) {
	interrupt := typedInterruptKeys(d)
	if interrupt == "" {
		return nil
	}
	if bracketed, err := i.screens.BracketedPaste(runner.TerminalSession); err != nil || !bracketed {
		return nil
	}
	return func(ctx context.Context) {
		if err := i.terminal.Write(ctx, runner.TerminalSession, []byte(interrupt)); err != nil {
			slog.WarnContext(ctx, "lifecycle: interrupt turn: type", "runner_id", runner.ID, "err", err)
		}
	}
}

func typedInterruptKeys(
	d *spawn.AliasDescriptor,
) string {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.Type == nil {
		return ""
	}
	return submit.Type.Interrupt
}
