package lifecycle

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnChecks struct {
	providers SpawnProviders
	contexts  SpawnThreadContexts
	records   SpawnRecords
	store     port.Ledger
}

func NewSpawnChecks(
	providers SpawnProviders,
	contexts SpawnThreadContexts,
	records SpawnRecords,
	store port.Ledger,
) *SpawnChecks {
	return &SpawnChecks{providers: providers, contexts: contexts, records: records, store: store}
}

func (c *SpawnChecks) Run(
	ctx context.Context,
	threadID string,
	providerID string,
	staged *modelselection.Selection,
) (
	pre SpawnPreflight,
	err error,
) {
	if err = c.providers.RequireEnabled(ctx, providerID); err != nil {
		return SpawnPreflight{}, err
	}
	mcpOn, err := c.providers.MCPEnabled(ctx, providerID)
	if err != nil {
		return SpawnPreflight{}, err
	}
	threads, err := c.contexts.Context(ctx, threadID)
	if err != nil {
		return SpawnPreflight{}, err
	}
	record, err := c.records.Get(ctx, threadID)
	if err != nil {
		return SpawnPreflight{}, fmt.Errorf("lifecycle: spawn runner: thread: %w", err)
	}
	st, err := c.store.State(ctx, threadID)
	if err != nil {
		return SpawnPreflight{}, fmt.Errorf("lifecycle: spawn runner: thread state: %w", err)
	}
	staged = movedPick(record, providerID, staged, st)
	selection := modelselection.Selection{Model: record.Model, Effort: record.Effort, PermissionLevel: record.PermissionLevel}
	if staged != nil {
		selection.Model, selection.Effort = staged.Model, staged.Effort
	}
	return SpawnPreflight{
		Record: record, MCPOn: mcpOn, Threads: threads, Selection: selection, Staged: staged,
		Left: len(st.LeftDirs()) > 0,
	}, nil
}

func movedPick(
	record threadrecord.Record,
	providerID string,
	staged *modelselection.Selection,
	st transcript.AliasLedgerState,
) *modelselection.Selection {
	unmoved := record.ProviderID == "" || record.ProviderID == providerID
	if staged != nil || unmoved {
		return staged
	}
	last := st.LastLaunch(providerID)
	return &modelselection.Selection{Model: last.LaunchModel, Effort: last.LaunchEffort}
}
