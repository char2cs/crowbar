package internal

import (
	"context"
	"fmt"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	foldermigrate "github.com/char2cs/crowbar/api/internal/app/repository/folder/migrate"
	operationimporter "github.com/char2cs/crowbar/api/internal/app/repository/operation/importer"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/importer"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const handoffOwner = domainextension.ID("git")

func openMigrate(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	impls, err := importImpls(ctx, e, in)
	if err != nil {
		return stack.Layers{}, nil, err
	}
	if err = e.Migration.RunPostOpen(ctx, impls); err != nil {
		return stack.Layers{}, nil, fmt.Errorf("run import: %w", err)
	}
	return in, nil, nil
}

func importImpls(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	impls migrate.Impls,
	err error,
) {
	args, err := importArgs(ctx, e, in)
	if err != nil {
		return nil, err
	}
	return observeSteps(e.Config.CommitHook, migration.Impls(args)), nil
}

func importArgs(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	args migration.ImplArgs,
	err error,
) {
	spaces, err := importer.New(in.Adapters.Store(adapter.Space))
	if err != nil {
		return args, err
	}
	operations, err := operationimporter.New(ctx, in.Adapters.Store(adapter.Operation))
	if err != nil {
		return args, fmt.Errorf("operation importer: %w", err)
	}
	folders := migrateFolders{folders: foldermigrate.NewImporter(in.Repos.Folder), owners: in.Agent.Importer()}
	return migration.ImplArgs{
		Spaces:    migrateSpaces{spaces: spaces, folders: foldermigrate.NewImporter(in.Repos.Folder)},
		Folders:   folders,
		Threads:   migrateThreads{threads: in.Agent.Importer()},
		Pending:   migratePending{migrateFolders: folders, operations: operations},
		Drop:      migrateDrop{operations: operations},
		Handoff:   extension.NewHandoff(in.Stores, handoffOwner),
		Terminals: migrateTerminals{sessions: in.Sessions},
		Moves:     migrateMoves{threads: in.Agent.Threads()},
		Clock:     e.Clock,
	}, nil
}
