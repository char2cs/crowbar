package compact

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/invoke"
)

const compactStartEvent = "compact_start"

type Thread interface {
	Compact(
		ctx context.Context,
		threadID string,
	) error
}

type thread struct {
	capabilities capability.CapabilitiesContext
	calls        invoke.CapabilitiesCalls
	prompts      invoke.CapabilitiesPrompts
	live         table.Table[runlive.RunnerExit]
	conns        registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func NewThread(
	capabilities capability.CapabilitiesContext,
	calls invoke.CapabilitiesCalls,
	prompts invoke.CapabilitiesPrompts,
	live table.Table[runlive.RunnerExit],
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
) Thread {
	return &thread{capabilities: capabilities, calls: calls, prompts: prompts, live: live, conns: conns}
}

func (c *thread) Compact(
	ctx context.Context,
	threadID string,
) error {
	view, err := c.capabilities.Of(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: compact: %w", err)
	}
	if view.Record.Surface == model.SurfaceTerminal {
		return invoke.ErrCompactionOffSurface
	}
	providerID := view.Record.ProviderID
	wire, payload, ok := c.calls.OutboundCall(view.Descriptor, compactStartEvent, map[string]string{invoke.SessionIDKey: threadID})
	if !ok {
		return fmt.Errorf("lifecycle: compact: %q declares no compaction gesture: %w", providerID, problem.ErrNotFound)
	}
	if wire == invoke.PromptWire {
		return c.prompt(ctx, threadID, providerID, payload[invoke.TextKey])
	}
	return c.send(ctx, threadID, providerID, wire)
}

func (c *thread) prompt(
	ctx context.Context,
	threadID string,
	providerID string,
	text string,
) error {
	if text == "" {
		return fmt.Errorf("lifecycle: compact: %q declares compact_start with no text: %w",
			providerID, problem.ErrInvalidArgument)
	}
	if err := c.prompts.Submit(ctx, threadID, text, uuid.NewString()); err != nil {
		return fmt.Errorf("lifecycle: compact: %w", err)
	}
	return nil
}

func (c *thread) send(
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
