package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

const shellStopEvent = "shell_stop"

type ShellstopText struct {
	capabilities *CapabilitiesContext
	calls        CapabilitiesCalls
	live         *RunnerLive
}

func NewShellstopText(
	capabilities *CapabilitiesContext,
	calls CapabilitiesCalls,
	live *RunnerLive,
) *ShellstopText {
	return &ShellstopText{capabilities: capabilities, calls: calls, live: live}
}

func (s *ShellstopText) Of(
	ctx context.Context,
	threadID string,
	shellID string,
) (
	text string,
	err error,
) {
	view, err := s.capabilities.Of(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: stop shell: %w", err)
	}
	if view.Record.Surface == session.SurfaceTerminal {
		return "", ErrShellStopOffSurface
	}
	if _, running := s.live.ByThread(threadID); !running {
		return "", fmt.Errorf("lifecycle: stop shell: the thread has no live agent to ask: %w", problem.ErrConflict)
	}
	wire, payload, ok := s.calls.OutboundCall(view.Descriptor, shellStopEvent, map[string]string{
		sessionIDKey: threadID,
		shellIDKey:   shellID,
	})
	if !ok {
		return "", fmt.Errorf("lifecycle: stop shell: the provider declares no way to end a shell: %w", problem.ErrNotFound)
	}
	if wire != promptWire || payload[textKey] == "" {
		return "", fmt.Errorf("lifecycle: stop shell: shell_stop must be a prompt with text: %w", problem.ErrInvalidArgument)
	}
	return payload[textKey], nil
}
