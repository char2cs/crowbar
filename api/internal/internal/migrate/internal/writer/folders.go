package writer

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	foldermigrate "github.com/char2cs/crowbar/api/internal/app/repository/folder/migrate"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Folders struct {
	Importer *foldermigrate.Importer
	Owners   *agent.Importer
}

func (m Folders) Open(
	context.Context,
	home.Home,
) (
	migration.FolderSession,
	error,
) {
	return m, nil
}

func (m Folders) PutFolder(
	ctx context.Context,
	write migration.FolderWrite,
) error {
	return m.Importer.Import(ctx, foldermigrate.Imported{Folder: write.Folder, Allocation: write.Allocation, Image: write.Image})
}

func (m Folders) MintThread(
	ctx context.Context,
	thread migration.FolderThread,
) error {
	if err := m.Owners.MintOwner(ctx, agent.ImportedOwner{ID: thread.ID, Space: thread.Space, Folder: thread.Folder}); err != nil {
		return fmt.Errorf("mint %s: %w", thread.ID, err)
	}
	return nil
}

func (Folders) Close() error {
	return nil
}
