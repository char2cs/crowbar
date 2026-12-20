package internal

import (
	"context"
	"fmt"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const handoffOwner = domainextension.ID("git")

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
	importFolder := in.repos.Folder.Migration.Import
	importOperation := in.repos.Operation.Importer.Import
	folders := migrateFolders{importFolder: importFolder, owners: in.agent.Importer()}
	return migration.ImplArgs{
		Spaces:    migrateSpaces{importSpace: in.repos.Space.Importer.Import, importFolder: importFolder},
		Folders:   folders,
		Threads:   migrateThreads{threads: in.agent.Importer()},
		Pending:   migratePending{migrateFolders: folders, importOperation: importOperation},
		Drop:      migrateDrop{importOperation: importOperation},
		Handoff:   extension.NewHandoff(in.stores, handoffOwner),
		Terminals: migrateTerminals{sessions: in.sessions},
		Moves:     migrateMoves{threads: in.agent.Threads()},
		Clock:     e.clock,
	}, nil
}
