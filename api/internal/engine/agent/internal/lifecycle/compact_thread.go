package lifecycle

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

const compactStartEvent = "compact_start"

type CompactThread struct {
	capabilities *CapabilitiesContext
	calls        CapabilitiesCalls
	prompts      CapabilitiesPrompts
	live         *RunnerLive
	conns        *RunnerConns
}

func NewCompactThread(
	capabilities *CapabilitiesContext,
	calls CapabilitiesCalls,
	prompts CapabilitiesPrompts,
	live *RunnerLive,
	conns *RunnerConns,
) *CompactThread {
	return &CompactThread{capabilities: capabilities, calls: calls, prompts: prompts, live: live, conns: conns}
}

func (c *CompactThread) Compact(
	ctx context.Context,
	threadID string,
) error {
	view, err := c.capabilities.Of(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: compact: %w", err)
	}
	if view.Record.Surface == session.SurfaceTerminal {
		return ErrCompactionOffSurface
	}
	providerID := view.Record.ProviderID
	wire, payload, ok := c.calls.OutboundCall(view.Descriptor, compactStartEvent, map[string]string{sessionIDKey: threadID})
	if !ok {
		return fmt.Errorf("lifecycle: compact: %q declares no compaction gesture: %w", providerID, problem.ErrNotFound)
	}
	if wire == promptWire {
		return c.prompt(ctx, threadID, providerID, payload[textKey])
	}
	return c.send(ctx, threadID, providerID, wire)
}

func (c *CompactThread) prompt(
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

func (c *CompactThread) send(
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
