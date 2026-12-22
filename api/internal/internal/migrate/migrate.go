package migrate

import (
	"context"
	"fmt"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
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
	impls := importImpls(e, in)
	if err = e.Migration.RunPostOpen(ctx, impls); err != nil {
		return stack.Layers{}, nil, fmt.Errorf("run import: %w", err)
	}
	return in, nil, nil
}

func importImpls(
	e stack.Env,
	in stack.Layers,
) migrateapply.Routines {
	return Observe(e.Config.CommitHook, migration.Impls(importArgs(e, in)))
}

func importArgs(
	e stack.Env,
	in stack.Layers,
) migration.ImplArgs {
	importFolder := in.Repos.Folder.Migration.Import
	importOperation := in.Repos.Operation.Importer.Import
	folders := writer.Folders{ImportFolder: importFolder, Owners: in.Agent.Importer}
	return migration.ImplArgs{
		Spaces:    writer.Spaces{ImportSpace: in.Repos.Space.Importer.Import, ImportFolder: importFolder},
		Folders:   folders,
		Threads:   writer.Threads{Importer: in.Agent.Importer},
		Pending:   writer.Pending{Folders: folders, ImportOperation: importOperation},
		Drop:      legacy.Drop{ImportOperation: importOperation},
		Handoff:   wire.Handoff(in.Stores, handoffOwner),
		Terminals: legacy.Terminals{Sessions: in.Sessions},
		Moves:     writer.Moves{Threads: in.Agent.ThreadRelocator},
		Clock:     e.Clock,
	}
}
