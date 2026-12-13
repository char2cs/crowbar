package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type migrateSpaces struct {
	spaces  *repospace.Importer
	folders *folder.Importer
}

func (m migrateSpaces) Open(
	context.Context,
	home.Home,
) (
	migration.SpaceSession,
	error,
) {
	return m, nil
}

func (m migrateSpaces) PutSpace(
	ctx context.Context,
	s space.Space,
) error {
	return m.spaces.Import(ctx, s)
}

func (m migrateSpaces) PutFolder(
	ctx context.Context,
	f domainfolder.Folder,
) error {
	return m.folders.Import(ctx, folder.Imported{Folder: f})
}

func (migrateSpaces) Close() error {
	return nil
}
