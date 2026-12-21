package invoke

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/capcall"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/google/uuid"
)

const compactStartEvent = "compact_start"

type compacting struct {
	capabilities func(ctx context.Context, threadID string) (view capcall.CapabilitiesView, err error)
	outboundCall func(d *descriptor.Descriptor, kind string, values map[string]string) (wire string, payload map[string]string, ok bool)
	submit       func(ctx context.Context, threadID, text, requestID string) error
	live         table.Table[runlive.RunnerExit]
	conns        registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func NewCompaction(
	capabilities func(ctx context.Context, threadID string) (view capcall.CapabilitiesView, err error),
	outboundCall func(d *descriptor.Descriptor, kind string, values map[string]string) (wire string, payload map[string]string, ok bool),
	submit func(ctx context.Context, threadID, text, requestID string) error,
	live table.Table[runlive.RunnerExit],
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
) Compaction {
	return &compacting{capabilities: capabilities, outboundCall: outboundCall, submit: submit, live: live, conns: conns}
}

func (c *compacting) Compact(
	ctx context.Context,
	threadID string,
) error {
	view, err := c.capabilities(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: compact: %w", err)
	}
	if view.Record.Surface == model.SurfaceTerminal {
		return capcall.ErrCompactionOffSurface
	}
	providerID := view.Record.ProviderID
	wire, payload, ok := c.outboundCall(view.Descriptor, compactStartEvent, map[string]string{capcall.SessionIDKey: threadID})
	if !ok {
		return fmt.Errorf("lifecycle: compact: %q declares no compaction gesture: %w", providerID, problem.ErrNotFound)
	}
	if wire == capcall.PromptWire {
		return c.prompt(ctx, threadID, providerID, payload[capcall.TextKey])
	}
	return c.send(ctx, threadID, providerID, wire)
}

func (c *compacting) prompt(
	ctx context.Context,
	threadID string,
	providerID string,
	text string,
) error {
	if text == "" {
		return fmt.Errorf("lifecycle: compact: %q declares compact_start with no text: %w",
			providerID, problem.ErrInvalidArgument)
	}
	if err := c.submit(ctx, threadID, text, uuid.NewString()); err != nil {
		return fmt.Errorf("lifecycle: compact: %w", err)
	}
	return nil
}

func (c *compacting) send(
	ctx context.Context,
	threadID string,
	providerID string,
	wire string,
) error {
	runner, _ := c.live.ByThread(threadID)
	conn, ok := c.conns.Get(runner.ID)
	if !ok {
		return fmt.Errorf("lifecycle: compact: %q compacts over the %q wire, which needs a live api "+
			"connection this thread does not currently have: %w", providerID, wire, problem.ErrUnavailable)
	}
	if err := conn.Driver.Send(ctx, compactStartEvent, nil); err != nil {
		return fmt.Errorf("lifecycle: compact: %w", err)
	}
	return nil
}
