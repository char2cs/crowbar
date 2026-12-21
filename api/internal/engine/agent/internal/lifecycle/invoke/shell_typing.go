package invoke

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/capcall"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
)

const shellStopEvent = "shell_stop"

type shellTyping struct {
	capabilities func(ctx context.Context, threadID string) (view capcall.CapabilitiesView, err error)
	outboundCall func(d *spawn.AliasDescriptor, kind string, values map[string]string) (wire string, payload map[string]string, ok bool)
	live         table.Table[runlive.RunnerExit]
}

func NewShellText(
	capabilities func(ctx context.Context, threadID string) (view capcall.CapabilitiesView, err error),
	outboundCall func(d *spawn.AliasDescriptor, kind string, values map[string]string) (wire string, payload map[string]string, ok bool),
	live table.Table[runlive.RunnerExit],
) ShellText {
	return &shellTyping{capabilities: capabilities, outboundCall: outboundCall, live: live}
}

func (s *shellTyping) Of(
	ctx context.Context,
	threadID string,
	shellID string,
) (
	text string,
	err error,
) {
	view, err := s.capabilities(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: stop shell: %w", err)
	}
	if view.Record.Surface == model.SurfaceTerminal {
		return "", capcall.ErrShellStopOffSurface
	}
	if _, running := s.live.ByThread(threadID); !running {
		return "", fmt.Errorf("lifecycle: stop shell: the thread has no live agent to ask: %w", problem.ErrConflict)
	}
	wire, payload, ok := s.outboundCall(view.Descriptor, shellStopEvent, map[string]string{
		capcall.SessionIDKey: threadID,
		capcall.ShellIDKey:   shellID,
	})
	if !ok {
		return "", fmt.Errorf("lifecycle: stop shell: the provider declares no way to end a shell: %w", problem.ErrNotFound)
	}
	if wire != capcall.PromptWire || payload[capcall.TextKey] == "" {
		return "", fmt.Errorf("lifecycle: stop shell: shell_stop must be a prompt with text: %w", problem.ErrInvalidArgument)
	}
	return payload[capcall.TextKey], nil
}
