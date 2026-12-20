package writer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	foldermigrate "github.com/char2cs/crowbar/api/internal/app/repository/folder/migrate"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/importer"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Spaces struct {
	Importer importer.Importer
	Folders  *foldermigrate.Importer
}

func (m Spaces) Open(
	context.Context,
	home.Home,
) (
	migration.SpaceSession,
	error,
) {
	return m, nil
}

func (m Spaces) PutSpace(
	ctx context.Context,
	s space.Space,
) error {
	return m.Importer.Import(ctx, s)
}

func (m Spaces) PutFolder(
	ctx context.Context,
	f domainfolder.Folder,
) error {
	return m.Folders.Import(ctx, foldermigrate.Imported{Folder: f})
}

func (Spaces) Close() error {
	return nil
}
