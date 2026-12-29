package runner

import (
	"context"
	"errors"
	"fmt"

	agentdomain "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	runnerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/runner"
)

type holding struct {
	injector mcpinject.Injector
	hook     deadletter.IngestHook
	lookup   runnerport.Lookup
	owners   ledger.Owners
	records  interface {
		Get(ctx context.Context, id string) (record.Record, error)
	}
	tools interface {
		MCPEnabled(ctx context.Context, providerID string) (bool, error)
	}
}

func (h holding) Verify(
	ctx context.Context,
	token string,
	server string,
) (
	caller agentdomain.Caller,
	err error,
) {
	runnerID, err := h.injector.VerifyRunner(token, server)
	if err != nil {
		return agentdomain.Caller{}, refusal(err)
	}
	runner, ok := h.lookup.RunnerByID(runnerID)
	if !ok {
		runner, ok, err = h.lookup.RecordedRunner(ctx, runnerID)
	}
	if err != nil {
		return agentdomain.Caller{}, fmt.Errorf("agent: verify runner %s: %w", runnerID, err)
	}
	if !ok {
		return agentdomain.Caller{}, fmt.Errorf("agent: verify runner %s: %w", runnerID, deadletter.ErrUnknownRunner)
	}
	return h.caller(ctx, runner.CurrentChatID)
}

func (h holding) VerifyRelay(
	ctx context.Context,
	token string,
	server string,
) (
	caller agentdomain.Caller,
	err error,
) {
	relayID, err := h.injector.VerifyRelay(token, server)
	if err != nil {
		return agentdomain.Caller{}, refusal(err)
	}
	threadID, ok, err := h.owners.RelayOwner(ctx, relayID)
	if err != nil {
		return agentdomain.Caller{}, fmt.Errorf("agent: verify relay %s: %w", relayID, err)
	}
	if !ok {
		return agentdomain.Caller{}, fmt.Errorf("agent: verify relay %s: %w", relayID, deadletter.ErrUnknownRunner)
	}
	return h.caller(ctx, threadID)
}

func (h holding) ToolsEnabled(
	ctx context.Context,
	providerID string,
) (
	bool,
	error,
) {
	return h.tools.MCPEnabled(ctx, providerID)
}

func (h holding) VerifyHook(
	token string,
	runnerID string,
) error {
	return refusal(h.injector.VerifyHook(token, runnerID))
}

func (h holding) Hook(
	ctx context.Context,
	runnerID string,
	provider string,
	event string,
	raw []byte,
	channel model.Channel,
) (
	deadletter.IngestReply,
	error,
) {
	return h.hook.Hook(ctx, runnerID, provider, event, raw, channel)
}

func (h holding) caller(
	ctx context.Context,
	threadID string,
) (
	agentdomain.Caller,
	error,
) {
	found, err := h.records.Get(ctx, threadID)
	if err != nil {
		return agentdomain.Caller{}, fmt.Errorf("agent: caller %s: %w", threadID, err)
	}
	return agentdomain.Caller{ThreadID: found.ID, SpaceID: found.SpaceID, ProviderID: found.ProviderID}, nil
}

func (h holding) DeadLetterCount(
	ctx context.Context,
) (
	int,
	error,
) {
	return h.hook.Refusals(ctx)
}

func refusal(
	err error,
) error {
	switch {
	case errors.Is(err, mcpinject.ErrUnauthorized):
		return ErrUnauthorized
	case errors.Is(err, mcpinject.ErrNotFound):
		return ErrServerNotInjected
	default:
		return err
	}
}
