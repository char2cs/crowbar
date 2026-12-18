package prepare

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnChecks struct {
	Providers spawnport.SpawnProviders
	contexts  spawnport.SpawnThreadContexts
	Records   spawnport.SpawnRecords
	Store     port.Ledger
}

func NewSpawnChecks(
	providers spawnport.SpawnProviders,
	contexts spawnport.SpawnThreadContexts,
	records spawnport.SpawnRecords,
	store port.Ledger,
) *SpawnChecks {
	return &SpawnChecks{Providers: providers, contexts: contexts, Records: records, Store: store}
}

func (c *SpawnChecks) Run(
	ctx context.Context,
	threadID string,
	providerID string,
	staged *model.Selection,
) (
	pre SpawnPreflight,
	err error,
) {
	if err = c.Providers.RequireEnabled(ctx, providerID); err != nil {
		return SpawnPreflight{}, err
	}
	mcpOn, err := c.Providers.MCPEnabled(ctx, providerID)
	if err != nil {
		return SpawnPreflight{}, err
	}
	threads, err := c.contexts.Context(ctx, threadID)
	if err != nil {
		return SpawnPreflight{}, err
	}
	record, err := c.Records.Get(ctx, threadID)
	if err != nil {
		return SpawnPreflight{}, fmt.Errorf("lifecycle: spawn runner: thread: %w", err)
	}
	st, err := c.Store.State(ctx, threadID)
	if err != nil {
		return SpawnPreflight{}, fmt.Errorf("lifecycle: spawn runner: thread state: %w", err)
	}
	staged = movedPick(record, providerID, staged, st)
	selection := model.Selection{Model: record.Model, Effort: record.Effort, PermissionLevel: record.PermissionLevel}
	if staged != nil {
		selection.Model, selection.Effort = staged.Model, staged.Effort
	}
	return SpawnPreflight{
		Record: record, MCPOn: mcpOn, Threads: threads, Selection: selection, Staged: staged,
		Left: len(st.LeftDirs()) > 0,
	}, nil
}

func movedPick(
	record thread.Record,
	providerID string,
	staged *model.Selection,
	st ledger.State,
) *model.Selection {
	unmoved := record.ProviderID == "" || record.ProviderID == providerID
	if staged != nil || unmoved {
		return staged
	}
	last := st.LastLaunch(providerID)
	return &model.Selection{Model: last.LaunchModel, Effort: last.LaunchEffort}
}
