package compact

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/invoke"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const compactStartEvent = "compact_start"

type Thread struct {
	capabilities *capability.CapabilitiesContext
	Calls        invoke.CapabilitiesCalls
	prompts      invoke.CapabilitiesPrompts
	Live         *live.RunnerLive
	Conns        *live.RunnerConns
}

func NewThread(
	capabilities *capability.CapabilitiesContext,
	calls invoke.CapabilitiesCalls,
	prompts invoke.CapabilitiesPrompts,
	live *live.RunnerLive,
	conns *live.RunnerConns,
) *Thread {
	return &Thread{capabilities: capabilities, Calls: calls, prompts: prompts, Live: live, Conns: conns}
}

func (c *Thread) Compact(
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
	wire, payload, ok := c.Calls.OutboundCall(view.Descriptor, compactStartEvent, map[string]string{invoke.SessionIDKey: threadID})
	if !ok {
		return fmt.Errorf("lifecycle: compact: %q declares no compaction gesture: %w", providerID, model.ErrProblemNotFound)
	}
	if wire == invoke.PromptWire {
		return c.prompt(ctx, threadID, providerID, payload[invoke.TextKey])
	}
	return c.send(ctx, threadID, providerID, wire)
}

func (c *Thread) prompt(
	ctx context.Context,
	threadID string,
	providerID string,
	text string,
) error {
	if text == "" {
		return fmt.Errorf("lifecycle: compact: %q declares compact_start with no text: %w",
			providerID, model.ErrProblemInvalidArgument)
	}
	if err := c.prompts.Submit(ctx, threadID, text, uuid.NewString()); err != nil {
		return fmt.Errorf("lifecycle: compact: %w", err)
	}
	return nil
}

func (c *Thread) send(
	ctx context.Context,
	threadID string,
	providerID string,
	wire string,
) error {
	runner, _ := c.Live.ByThread(threadID)
	conn, ok := c.Conns.Get(runner.ID)
	if !ok {
		return fmt.Errorf("lifecycle: compact: %q compacts over the %q wire, which needs a live api "+
			"connection this thread does not currently have: %w", providerID, wire, model.ErrProblemUnavailable)
	}
	if err := conn.Driver.Send(ctx, compactStartEvent, nil); err != nil {
		return fmt.Errorf("lifecycle: compact: %w", err)
	}
	return nil
}
