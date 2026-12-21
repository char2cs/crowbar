package prepare

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnChecks interface {
	Run(
		ctx context.Context,
		threadID string,
		providerID string,
		staged *modelselection.Selection,
	) (
		pre spawnflow.SpawnPreflight,
		err error,
	)
}

type spawnChecks struct {
	providers spawnport.SpawnProviders
	contexts  spawnport.SpawnThreadContexts
	records   spawnport.SpawnRecords
	store     port.Ledger
}

func NewSpawnChecks(
	providers spawnport.SpawnProviders,
	contexts spawnport.SpawnThreadContexts,
	records spawnport.SpawnRecords,
	store port.Ledger,
) SpawnChecks {
	return &spawnChecks{providers: providers, contexts: contexts, records: records, store: store}
}

func (c *spawnChecks) Run(
	ctx context.Context,
	threadID string,
	providerID string,
	staged *modelselection.Selection,
) (
	pre spawnflow.SpawnPreflight,
	err error,
) {
	if err = c.providers.RequireEnabled(ctx, providerID); err != nil {
		return spawnflow.SpawnPreflight{}, err
	}
	mcpOn, err := c.providers.MCPEnabled(ctx, providerID)
	if err != nil {
		return spawnflow.SpawnPreflight{}, err
	}
	threads, err := c.contexts.Context(ctx, threadID)
	if err != nil {
		return spawnflow.SpawnPreflight{}, err
	}
	record, err := c.records.Get(ctx, threadID)
	if err != nil {
		return spawnflow.SpawnPreflight{}, fmt.Errorf("lifecycle: spawn runner: thread: %w", err)
	}
	st, err := c.store.State(ctx, threadID)
	if err != nil {
		return spawnflow.SpawnPreflight{}, fmt.Errorf("lifecycle: spawn runner: thread state: %w", err)
	}
	staged = movedPick(record, providerID, staged, st)
	selection := modelselection.Selection{Model: record.Model, Effort: record.Effort, PermissionLevel: record.PermissionLevel}
	if staged != nil {
		selection.Model, selection.Effort = staged.Model, staged.Effort
	}
	return spawnflow.SpawnPreflight{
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
