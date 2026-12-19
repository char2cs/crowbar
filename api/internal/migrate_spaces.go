package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	foldermigrate "github.com/char2cs/crowbar/api/internal/app/repository/folder/migrate"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/importer"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type migrateSpaces struct {
	spaces  importer.Importer
	folders *foldermigrate.Importer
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
	return m.folders.Import(ctx, foldermigrate.Imported{Folder: f})
}

func (migrateSpaces) Close() error {
	return nil
}
