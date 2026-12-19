package migrate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/writer"
)

type Importer struct {
	writer *writer.Writer
}

func NewImporter(
	repo *folder.Repository,
) *Importer {
	return &Importer{writer: repo.Writer}
}

func (i *Importer) Import(
	ctx context.Context,
	imported Imported,
) error {
	return i.writer.Import(ctx, imported.Folder, imported.Allocation, imported.Image)
}
