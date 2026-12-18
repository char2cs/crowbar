package transcript

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var (
	ErrUnknownRunner       = fmt.Errorf("transcript: unknown runner: %w", problem.ErrNotFound)
	ErrUnmappable          = fmt.Errorf("transcript: unmappable hook: %w", problem.ErrUnprocessable)
	ErrForeignConversation = errors.New("transcript: hook does not describe this CLI's own conversation")
	ErrHookVariantMismatch = errors.New("transcript: hook is of another variant of this CLI")
)

type IngestHook struct {
	deps IngestHookDeps
}

func NewIngestHook(
	deps IngestHookDeps,
) *IngestHook {
	return &IngestHook{deps: deps}
}

func (i *IngestHook) Hook(
	ctx context.Context,
	runnerID string,
	provider string,
	event string,
	raw []byte,
	channel session.Channel,
) (
	IngestReply,
	error,
) {
	call := deadletterCall{runnerID: runnerID, provider: provider, event: event, raw: raw}
	runner, ok, err := i.resolve(ctx, runnerID)
	if err != nil {
		return IngestReply{}, i.refuse(ctx, call, "", reasonUnknownRunner, err)
	}
	if !ok {
		slog.DebugContext(ctx, "transcript: drop a hook of an erased chat's runner", "runner_id", runnerID, "event", event)
		return IngestReply{}, ErrUnknownRunner
	}
	chatID := runner.CurrentChatID
	if provider != "" && provider != runner.ProviderID {
		slog.WarnContext(ctx, "transcript: hook names another provider than its runner",
			"hook_provider", provider, "runner_provider", runner.ProviderID, "runner_id", runnerID)
	}
	agent, err := i.deps.Agents.HookAgent(ctx, runner)
	if err != nil {
		return IngestReply{}, i.refuse(ctx, call, chatID, reasonNoDescriptor, fmt.Errorf("transcript: resolve descriptor: %w", err))
	}
	if event == hook.Telemetry {
		return IngestReply{}, i.record(ctx, call, runner, func() error {
			return i.deps.Turns.RecordTelemetry(ctx, runner, agent, raw, channel)
		})
	}
	return i.dispatch(ctx, call, runner, agent, channel)
}

func (i *IngestHook) dispatch(
	ctx context.Context,
	call deadletterCall,
	runner session.Runner,
	agent port.HookAgent,
	channel session.Channel,
) (
	reply IngestReply,
	err error,
) {
	ev, err := agent.Parser.ParseHook(call.event, call.raw, channel)
	switch {
	case errors.Is(err, ErrHookVariantMismatch):
		return IngestReply{}, nil
	case errors.Is(err, ErrForeignConversation):
		return IngestReply{}, i.deadLetter(ctx, call, runner.CurrentChatID, reasonForeign)
	case err != nil:
		return IngestReply{}, i.unmappable(ctx, call, runner, err)
	}
	err = i.record(ctx, call, runner, func() (err error) {
		reply.Body, reply.Ask, err = i.deps.Turns.Dispatch(ctx, runner, agent, ev, call.raw, channel)
		return err
	})
	if err != nil {
		return IngestReply{}, err
	}
	return reply, nil
}

func (i *IngestHook) resolve(
	ctx context.Context,
	runnerID string,
) (
	runner session.Runner,
	ok bool,
	err error,
) {
	if runner, ok = i.deps.Runners.RunnerByID(runnerID); ok {
		return runner, true, nil
	}
	runner, ok, err = i.deps.Runners.RecordedRunner(ctx, runnerID)
	if err != nil {
		return session.Runner{}, false, fmt.Errorf("transcript: resolve runner %s: %w", runnerID, err)
	}
	return runner, ok, nil
}

func (i *IngestHook) record(
	ctx context.Context,
	call deadletterCall,
	runner session.Runner,
	write func() error,
) error {
	chatID := runner.CurrentChatID
	unlock, err := i.deps.Locks.Lock(ctx, chatID)
	if err != nil {
		return i.refuse(ctx, call, chatID, reasonSenderGone, fmt.Errorf("transcript: %s: %w", call.event, err))
	}
	defer unlock()
	return i.classify(ctx, call, chatID, write())
}

func (i *IngestHook) classify(
	ctx context.Context,
	call deadletterCall,
	chatID string,
	err error,
) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrForeignConversation):
		return i.deadLetter(ctx, call, chatID, reasonForeign)
	case errors.Is(err, port.ErrHookNotRecorded):
		return i.deadLetter(ctx, call, chatID, reasonNotRecorded)
	case errors.Is(err, problem.ErrUnprocessable):
		return i.refuse(ctx, call, chatID, reasonUnmappable, fmt.Errorf("%w: %s: %w", ErrUnmappable, call.event, err))
	case errors.Is(err, problem.ErrNotFound):
		return i.refuse(ctx, call, chatID, reasonUnknownChat, fmt.Errorf("transcript: %s: %w", call.event, err))
	}
	return i.refuse(ctx, call, chatID, reasonWriteFailed, fmt.Errorf("transcript: %s: %w", call.event, err))
}
