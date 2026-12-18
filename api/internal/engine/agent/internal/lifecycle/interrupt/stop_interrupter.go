package interrupt

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/haltdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/invoke"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const interruptEvent = "interrupt"

type StopInterrupter struct {
	Conns       *live.RunnerConns
	descriptors spawnport.SpawnDescriptors
	Calls       invoke.CapabilitiesCalls
	Terminal    port.Terminal
	screens     haltdep.StopScreens
}

func NewStopInterrupter(
	conns *live.RunnerConns,
	descriptors spawnport.SpawnDescriptors,
	calls invoke.CapabilitiesCalls,
	terminal port.Terminal,
	screens haltdep.StopScreens,
) *StopInterrupter {
	return &StopInterrupter{Conns: conns, descriptors: descriptors, Calls: calls, Terminal: terminal, screens: screens}
}

func (i *StopInterrupter) For(
	ctx context.Context,
	runner model.Runner,
) func(context.Context) {
	conn, viaAPI := i.Conns.Get(runner.ID)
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
	conn *live.RunnerConn,
	runner model.Runner,
	d *spawn.AliasDescriptor,
) func(context.Context) {
	wire, _, ok := i.Calls.OutboundCall(d, interruptEvent, nil)
	if !ok || wire == invoke.PromptWire {
		return nil
	}
	return func(ctx context.Context) {
		if err := conn.Driver.Send(ctx, interruptEvent, nil); err != nil {
			slog.WarnContext(ctx, "lifecycle: interrupt turn: send", "runner_id", runner.ID, "err", err)
		}
	}
}

func (i *StopInterrupter) typed(
	runner model.Runner,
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
		if err := i.Terminal.Write(ctx, runner.TerminalSession, []byte(interrupt)); err != nil {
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
