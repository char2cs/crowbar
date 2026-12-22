package prepare

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type checking struct {
	providers supplier.Providers
	contexts  supplier.ThreadContexts
	records   supplier.Records
	store     ledgerport.Ledger
}

func NewChecks(
	providers supplier.Providers,
	contexts supplier.ThreadContexts,
	records supplier.Records,
	store ledgerport.Ledger,
) Checks {
	return &checking{providers: providers, contexts: contexts, records: records, store: store}
}

func (c *checking) Run(
	ctx context.Context,
	threadID string,
	providerID string,
	staged *modelselection.Selection,
) (
	pre flow.Preflight,
	err error,
) {
	if err = c.providers.RequireEnabled(ctx, providerID); err != nil {
		return flow.Preflight{}, err
	}
	mcpOn, err := c.providers.MCPEnabled(ctx, providerID)
	if err != nil {
		return flow.Preflight{}, err
	}
	threads, err := c.contexts.Context(ctx, threadID)
	if err != nil {
		return flow.Preflight{}, err
	}
	record, err := c.records.Get(ctx, threadID)
	if err != nil {
		return flow.Preflight{}, fmt.Errorf("lifecycle: spawn runner: thread: %w", err)
	}
	st, err := c.store.State(ctx, threadID)
	if err != nil {
		return flow.Preflight{}, fmt.Errorf("lifecycle: spawn runner: thread state: %w", err)
	}
	staged = movedPick(record, providerID, staged, st)
	selection := modelselection.Selection{Model: record.Model, Effort: record.Effort, PermissionLevel: record.PermissionLevel}
	if staged != nil {
		selection.Model, selection.Effort = staged.Model, staged.Effort
	}
	return flow.Preflight{
		Record: record, MCPOn: mcpOn, Threads: threads, Selection: selection, Staged: staged,
		Left: len(st.LeftDirs()) > 0,
	}, nil
}

func movedPick(
	record modelrecord.Record,
	providerID string,
	staged *modelselection.Selection,
	st ledger.State,
) *modelselection.Selection {
	unmoved := record.ProviderID == "" || record.ProviderID == providerID
	if staged != nil || unmoved {
		return staged
	}
	last := st.LastLaunch(providerID)
	return &modelselection.Selection{Model: last.LaunchModel, Effort: last.LaunchEffort}
}
