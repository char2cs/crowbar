package internal

import (
	"context"
	"fmt"

	operationimporter "github.com/char2cs/crowbar/api/internal/app/repository/operation/importer"
	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/importer"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const handoffOwner = domain.ExtensionID("git")

func openMigrate(
	ctx context.Context,
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	impls, err := importImpls(ctx, e, in)
	if err != nil {
		return layers{}, nil, err
	}
	if err = e.migration.RunPostOpen(ctx, impls); err != nil {
		return layers{}, nil, fmt.Errorf("run import: %w", err)
	}
	return in, nil, nil
}

func importImpls(
	ctx context.Context,
	e env,
	in layers,
) (
	impls migrate.Impls,
	err error,
) {
	args, err := importArgs(ctx, e, in)
	if err != nil {
		return nil, err
	}
	return observeSteps(e.cfg.commitHook, migration.Impls(args)), nil
}

func importArgs(
	ctx context.Context,
	e env,
	in layers,
) (
	args migration.ImplArgs,
	err error,
) {
	spaces, err := importer.New(in.adapters.Store(adapter.Space))
	if err != nil {
		return args, err
	}
	operations, err := operationimporter.New(ctx, in.adapters.Store(adapter.Operation))
	if err != nil {
		return args, fmt.Errorf("operation importer: %w", err)
	}
	folders := migrateFolders{folders: folder.NewImporter(in.repos.Folder), owners: in.agent.Importer()}
	return migration.ImplArgs{
		Spaces:    migrateSpaces{spaces: spaces, folders: folder.NewImporter(in.repos.Folder)},
		Folders:   folders,
		Threads:   migrateThreads{threads: in.agent.Importer()},
		Pending:   migratePending{migrateFolders: folders, operations: operations},
		Drop:      migrateDrop{operations: operations},
		Handoff:   extension.NewHandoff(in.stores, handoffOwner),
		Terminals: migrateTerminals{sessions: in.sessions},
		Moves:     migrateMoves{threads: in.agent.Threads()},
		Clock:     e.clock,
	}, nil
}
