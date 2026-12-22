package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	runnerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Runners struct {
	injector mcpinject.Injector
	hook     deadletter.IngestHook
	desk     *answer.Desk
	lookup   runnerport.Lookup
	owners   ledger.Owners
	records  *store.Store
}

func newRunners(
	ports Ports,
	stage *graph.Built,
) *Runners {
	return &Runners{
		injector: stage.Spawn.Injector,
		hook:     stage.Ingest.Hook,
		desk:     stage.Desk,
		lookup:   lookup.NewRunners(stage.Live.Table, ports.LedgerOwners, lookup.NewPresence(stage.Records.Get)),
		owners:   ports.LedgerOwners,
		records:  stage.Records,
	}
}

func (r *Runners) Verify(
	ctx context.Context,
	token string,
	server string,
) (
	caller Caller,
	err error,
) {
	runnerID, err := r.injector.VerifyRunner(token, server)
	if err != nil {
		return Caller{}, refusal(err)
	}
	runner, ok := r.lookup.RunnerByID(runnerID)
	if !ok {
		runner, ok, err = r.lookup.RecordedRunner(ctx, runnerID)
	}
	if err != nil {
		return Caller{}, fmt.Errorf("agent: verify runner %s: %w", runnerID, err)
	}
	if !ok {
		return Caller{}, fmt.Errorf("agent: verify runner %s: %w", runnerID, ErrUnknownRunner)
	}
	return r.caller(ctx, runner.CurrentChatID)
}

func (r *Runners) VerifyRelay(
	ctx context.Context,
	token string,
	server string,
) (
	caller Caller,
	err error,
) {
	relayID, err := r.injector.VerifyRelay(token, server)
	if err != nil {
		return Caller{}, refusal(err)
	}
	threadID, ok, err := r.owners.RelayOwner(ctx, relayID)
	if err != nil {
		return Caller{}, fmt.Errorf("agent: verify relay %s: %w", relayID, err)
	}
	if !ok {
		return Caller{}, fmt.Errorf("agent: verify relay %s: %w", relayID, ErrUnknownRunner)
	}
	return r.caller(ctx, threadID)
}

func (r *Runners) VerifyHook(
	token string,
	runnerID string,
) error {
	return refusal(r.injector.VerifyHook(token, runnerID))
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

func (r *Runners) Hook(
	ctx context.Context,
	runnerID string,
	provider string,
	event string,
	raw []byte,
	channel Channel,
) (
	HookReply,
	error,
) {
	return r.hook.Hook(ctx, runnerID, provider, event, raw, channel)
}

func (r *Runners) caller(
	ctx context.Context,
	threadID string,
) (
	Caller,
	error,
) {
	record, err := r.records.Get(ctx, threadID)
	if err != nil {
		return Caller{}, fmt.Errorf("agent: caller %s: %w", threadID, err)
	}
	return Caller{ThreadID: record.ID, SpaceID: record.SpaceID, ProviderID: record.ProviderID}, nil
}

func (r *Runners) DeadLetterCount(
	ctx context.Context,
) (
	int,
	error,
) {
	return r.hook.Refusals(ctx)
}
