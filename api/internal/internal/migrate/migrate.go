package migrate

import (
	"context"
	"fmt"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/internal/migrate/internal/legacy"
	"github.com/char2cs/crowbar/api/internal/internal/migrate/internal/writer"
)

const handoffOwner = domainextension.ID("git")

func Open(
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
	return Observe(e.Config.CommitHook, migration.Impls(args)), nil
}

func importArgs(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	args migration.ImplArgs,
	err error,
) {
	importFolder := in.Repos.Folder.Migration.Import
	importOperation := in.Repos.Operation.Importer.Import
	folders := writer.Folders{ImportFolder: importFolder, Owners: in.Agent.Importer()}
	return migration.ImplArgs{
		Spaces:    writer.Spaces{ImportSpace: in.Repos.Space.Importer.Import, ImportFolder: importFolder},
		Folders:   folders,
		Threads:   writer.Threads{Importer: in.Agent.Importer()},
		Pending:   writer.Pending{Folders: folders, ImportOperation: importOperation},
		Drop:      legacy.Drop{ImportOperation: importOperation},
		Handoff:   in.Stores.Handoff(handoffOwner),
		Terminals: legacy.Terminals{Sessions: in.Sessions},
		Moves:     writer.Moves{Threads: in.Agent.Threads()},
		Clock:     e.Clock,
	}, nil
}
