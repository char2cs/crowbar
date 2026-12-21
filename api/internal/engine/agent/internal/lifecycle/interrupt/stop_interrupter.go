package interrupt

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/haltdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/invoke"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const interruptEvent = "interrupt"

type StopInterrupter interface {
	For(
		ctx context.Context,
		runner model.Runner,
	) func(context.Context)
}

type stopInterrupter struct {
	conns       registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	descriptors spawnport.SpawnDescriptors
	calls       invoke.CapabilitiesCalls
	terminal    port.Terminal
	screens     haltdep.StopScreens
}

func NewStopInterrupter(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	descriptors spawnport.SpawnDescriptors,
	calls invoke.CapabilitiesCalls,
	terminal port.Terminal,
	screens haltdep.StopScreens,
) StopInterrupter {
	return &stopInterrupter{conns: conns, descriptors: descriptors, calls: calls, terminal: terminal, screens: screens}
}

func (i *stopInterrupter) For(
	ctx context.Context,
	runner model.Runner,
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

func (i *stopInterrupter) api(
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	runner model.Runner,
	d *spawn.AliasDescriptor,
) func(context.Context) {
	wire, _, ok := i.calls.OutboundCall(d, interruptEvent, nil)
	if !ok || wire == invoke.PromptWire {
		return nil
	}
	return func(ctx context.Context) {
		if err := conn.Driver.Send(ctx, interruptEvent, nil); err != nil {
			slog.WarnContext(ctx, "lifecycle: interrupt turn: send", "runner_id", runner.ID, "err", err)
		}
	}
}

func (i *stopInterrupter) typed(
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
