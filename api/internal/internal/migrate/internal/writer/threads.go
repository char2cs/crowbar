package writer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Threads struct {
	Importer interface {
		Put(ctx context.Context, imported agent.ImportedThread) error
	}
}

func (m Threads) Open(
	context.Context,
	home.Home,
) (
	migration.ThreadSession,
	error,
) {
	return m, nil
}

func (m Threads) PutThread(
	ctx context.Context,
	write migration.ThreadWrite,
) error {
	record := write.Record
	return m.Importer.Put(ctx, agent.ImportedThread{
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

func (Threads) Close() error {
	return nil
}
