package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type migrateThreads struct {
	threads *agent.Importer
}

func (m migrateThreads) Open(
	context.Context,
	home.Home,
) (
	migration.ThreadSession,
	error,
) {
	return m, nil
}

func (m migrateThreads) PutThread(
	ctx context.Context,
	write migration.ThreadWrite,
) error {
	record := write.Record
	return m.threads.Put(ctx, agent.ImportedThread{
		ID:                      record.ID,
		Space:                   record.Space,
		Placement:               write.Placement,
		Title:                   record.Title,
		TitleLocked:             record.TitleLocked,
		CreatedAt:               record.CreatedAt,
		Cwd:                     record.Cwd,
		ProviderID:              record.ProviderID,
		Model:                   record.Model,
		Effort:                  record.Effort,
		PermissionLevel:         record.PermissionLevel,
		PermissionLevelExplicit: record.PermissionLevelExplicit,
		Surface:                 record.Surface,
	})
}

func (migrateThreads) Close() error {
	return nil
}
