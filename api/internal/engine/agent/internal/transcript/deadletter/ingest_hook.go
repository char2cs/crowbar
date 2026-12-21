package deadletter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var (
	ErrUnknownRunner       = fmt.Errorf("transcript: unknown runner: %w", problem.ErrNotFound)
	ErrUnmappable          = fmt.Errorf("transcript: unmappable hook: %w", problem.ErrUnprocessable)
	ErrForeignConversation = errors.New("transcript: hook does not describe this CLI's own conversation")
	ErrHookVariantMismatch = errors.New("transcript: hook is of another variant of this CLI")
)

type IngestHook interface {
	Refusals(
		ctx context.Context,
	) (
		int,
		error,
	)
	Hook(
		ctx context.Context,
		runnerID string,
		provider string,
		event string,
		raw []byte,
		channel model.Channel,
	) (
		IngestReply,
		error,
	)
	Dispatch(
		ctx context.Context,
		call deadletterCall,
		runner model.Runner,
		agent port.HookAgent,
		channel model.Channel,
	) (
		reply IngestReply,
		err error,
	)
}

type ingestHook struct {
	deps IngestHookDeps
}

func NewIngestHook(
	deps IngestHookDeps,
) IngestHook {
	return &ingestHook{deps: deps}
}

func (i *ingestHook) Hook(
	ctx context.Context,
	runnerID string,
	provider string,
	event string,
	raw []byte,
	channel model.Channel,
) (
	IngestReply,
	error,
) {
	call := deadletterCall{runnerID: runnerID, provider: provider, event: event, Raw: raw}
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
	if event == canonical.HookTelemetry {
		return IngestReply{}, i.record(ctx, call, runner, func() error {
			return i.deps.Turns.RecordTelemetry(ctx, runner, agent, raw, channel)
		})
	}
	return i.Dispatch(ctx, call, runner, agent, channel)
}

func (i *ingestHook) Dispatch(
	ctx context.Context,
	call deadletterCall,
	runner model.Runner,
	agent port.HookAgent,
	channel model.Channel,
) (
	reply IngestReply,
	err error,
) {
	ev, err := agent.Parser.ParseHook(call.event, call.Raw, channel)
	switch {
	case errors.Is(err, ErrHookVariantMismatch):
		return IngestReply{}, nil
	case errors.Is(err, ErrForeignConversation):
		return IngestReply{}, i.deadLetter(ctx, call, runner.CurrentChatID, ReasonForeign)
	case err != nil:
		return IngestReply{}, i.unmappable(ctx, call, runner, err)
	}
	err = i.record(ctx, call, runner, func() (err error) {
		reply.Body, reply.Ask, err = i.deps.Turns.Dispatch(ctx, runner, agent, ev, call.Raw, channel)
		return err
	})
	if err != nil {
		return IngestReply{}, err
	}
	return reply, nil
}

func (i *ingestHook) resolve(
	ctx context.Context,
	runnerID string,
) (
	runner model.Runner,
	ok bool,
	err error,
) {
	if runner, ok = i.deps.Runners.RunnerByID(runnerID); ok {
		return runner, true, nil
	}
	runner, ok, err = i.deps.Runners.RecordedRunner(ctx, runnerID)
	if err != nil {
		return model.Runner{}, false, fmt.Errorf("transcript: resolve runner %s: %w", runnerID, err)
	}
	return runner, ok, nil
}

func (i *ingestHook) record(
	ctx context.Context,
	call deadletterCall,
	runner model.Runner,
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

func (i *ingestHook) classify(
	ctx context.Context,
	call deadletterCall,
	chatID string,
	err error,
) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrForeignConversation):
		return i.deadLetter(ctx, call, chatID, ReasonForeign)
	case errors.Is(err, port.ErrHookNotRecorded):
		return i.deadLetter(ctx, call, chatID, ReasonNotRecorded)
	case errors.Is(err, problem.ErrUnprocessable):
		return i.refuse(ctx, call, chatID, reasonUnmappable, fmt.Errorf("%w: %s: %w", ErrUnmappable, call.event, err))
	case errors.Is(err, problem.ErrNotFound):
		return i.refuse(ctx, call, chatID, reasonUnknownChat, fmt.Errorf("transcript: %s: %w", call.event, err))
	}
	return i.refuse(ctx, call, chatID, ReasonWriteFailed, fmt.Errorf("transcript: %s: %w", call.event, err))
}
