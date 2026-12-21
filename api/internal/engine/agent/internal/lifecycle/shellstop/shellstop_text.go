package shellstop

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/invoke"
)

const shellStopEvent = "shell_stop"

type Text interface {
	Of(
		ctx context.Context,
		threadID string,
		shellID string,
	) (
		text string,
		err error,
	)
}

type text struct {
	capabilities capability.CapabilitiesContext
	calls        invoke.CapabilitiesCalls
	live         table.Table[runlive.RunnerExit]
}

func NewText(
	capabilities capability.CapabilitiesContext,
	calls invoke.CapabilitiesCalls,
	live table.Table[runlive.RunnerExit],
) Text {
	return &text{capabilities: capabilities, calls: calls, live: live}
}

func (s *text) Of(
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
	if view.Record.Surface == model.SurfaceTerminal {
		return "", invoke.ErrShellStopOffSurface
	}
	if _, running := s.live.ByThread(threadID); !running {
		return "", fmt.Errorf("lifecycle: stop shell: the thread has no live agent to ask: %w", problem.ErrConflict)
	}
	wire, payload, ok := s.calls.OutboundCall(view.Descriptor, shellStopEvent, map[string]string{
		invoke.SessionIDKey: threadID,
		invoke.ShellIDKey:   shellID,
	})
	if !ok {
		return "", fmt.Errorf("lifecycle: stop shell: the provider declares no way to end a shell: %w", problem.ErrNotFound)
	}
	if wire != invoke.PromptWire || payload[invoke.TextKey] == "" {
		return "", fmt.Errorf("lifecycle: stop shell: shell_stop must be a prompt with text: %w", problem.ErrInvalidArgument)
	}
	return payload[invoke.TextKey], nil
}
