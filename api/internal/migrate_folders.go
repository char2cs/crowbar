package internal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type migrateFolders struct {
	importFolder func(context.Context, folder.Imported) error
	owners       *agent.Importer
}

func (m migrateFolders) Open(
	context.Context,
	home.Home,
) (
	migration.FolderSession,
	error,
) {
	return m, nil
}

func (m migrateFolders) PutFolder(
	ctx context.Context,
	write migration.FolderWrite,
) error {
	return m.importFolder(ctx, folder.Imported{Folder: write.Folder, Allocation: write.Allocation, Image: write.Image})
}

func (m migrateFolders) MintThread(
	ctx context.Context,
	thread migration.FolderThread,
) error {
	if err := m.owners.MintOwner(ctx, agent.ImportedOwner{ID: thread.ID, Space: thread.Space, Folder: thread.Folder}); err != nil {
		return fmt.Errorf("mint %s: %w", thread.ID, err)
	}
	return nil
}

func (migrateFolders) Close() error {
	return nil
}
