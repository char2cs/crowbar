package interrupt

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/capcall"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

const interruptEvent = "interrupt"

type interrupting struct {
	conns          registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	descriptors    supplier.Descriptors
	outboundCall   func(d *spawn.AliasDescriptor, kind string, values map[string]string) (wire string, payload map[string]string, ok bool)
	terminal       terminalport.Host
	bracketedPaste func(sessionID string) (bool, error)
}

func NewInterrupt(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	descriptors supplier.Descriptors,
	outboundCall func(d *spawn.AliasDescriptor, kind string, values map[string]string) (wire string, payload map[string]string, ok bool),
	terminal terminalport.Host,
	bracketedPaste func(sessionID string) (bool, error),
) Interrupt {
	return &interrupting{conns: conns, descriptors: descriptors, outboundCall: outboundCall, terminal: terminal, bracketedPaste: bracketedPaste}
}

func (i *interrupting) For(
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

func (i *interrupting) api(
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	runner model.Runner,
	d *spawn.AliasDescriptor,
) func(context.Context) {
	wire, _, ok := i.outboundCall(d, interruptEvent, nil)
	if !ok || wire == capcall.PromptWire {
		return nil
	}
	return func(ctx context.Context) {
		if err := conn.Driver.Send(ctx, interruptEvent, nil); err != nil {
			slog.WarnContext(ctx, "lifecycle: interrupt turn: send", "runner_id", runner.ID, "err", err)
		}
	}
}

func (i *interrupting) typed(
	runner model.Runner,
	d *spawn.AliasDescriptor,
) func(context.Context) {
	interrupt := typedInterruptKeys(d)
	if interrupt == "" {
		return nil
	}
	if bracketed, err := i.bracketedPaste(runner.TerminalSession); err != nil || !bracketed {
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
