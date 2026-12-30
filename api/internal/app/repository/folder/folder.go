package folder

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/access"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/agent"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/extension"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/migrate"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/query"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
)

const (
	shards     = 8
	workers    = 2
	queueDepth = 1000
	allEvents  = `^folder\.`
)

func New(
	ctx context.Context,
	db *gorm.DB,
	events asynxModels.Store,
	snapshots asynxModels.SnapshotStore,
	blobs blob.Store,
	home string,
	roots Roots,
) (
	*Repository,
	error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("folder repository: %w", err)
	}
	ax, err := asynx.New[ledger.Aggregate]().
		WithEventStore(events).
		WithSnapshotStore(snapshots).
		WithShardingOpts(asynx.ShardingOpts{Shards: shards, WorkersPerShard: workers, QueueDepth: queueDepth}).
		WithSyncProjection(allEvents, store.Project).
		Build()
	if err != nil {
		return nil, fmt.Errorf("folder repository: build: %w", err)
	}
	look := store.NewLookup(rows)
	writer := command.NewWriter(ax, rows, blobs, home)
	reads := query.New(rows, blobs)
	return &Repository{
		Writer:    writer,
		Reads:     reads,
		Access:    accessRoles(look, roots),
		Agent:     agentRoles(writer, look, roots),
		Extension: extensionRoles(writer, reads, look),
		Migration: migrate.NewImporter(writer),
	}, nil
}

func accessRoles(
	look store.Lookup,
	roots Roots,
) access.Access {
	return access.Access{
		Folders:   access.NewFolders(look, roots),
		Documents: access.NewDocuments(look, roots),
		Terminal:  access.NewTerminal(look, roots),
	}
}

func agentRoles(
	writer *command.Writer,
	look store.Lookup,
	roots Roots,
) agent.Agent {
	return agent.Agent{
		Placement: agent.NewPlacement(writer, look),
		Tree:      agent.NewTree(look),
		Roots:     agent.NewRoots(roots),
		Folders:   agent.NewFolders(look),
		Owned:     agent.NewOwned(look),
	}
}

func extensionRoles(
	writer *command.Writer,
	reads *query.Reads,
	look store.Lookup,
) extension.Extension {
	return extension.Extension{
		Folders:     extension.NewFolders(writer, look),
		Options:     extension.NewOptions(writer),
		Paths:       extension.NewPaths(writer, reads),
		Ignore:      extension.NewIgnore(writer, look),
		Icons:       extension.NewIcons(writer),
		Allocations: extension.NewAllocations(look),
	}
}
