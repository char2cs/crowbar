package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
)

type Importer struct {
	writer *command.Writer
}

func NewImporter(
	repo *Repository,
) *Importer {
	return &Importer{writer: repo.Writer}
}

func (i *Importer) Import(
	ctx context.Context,
	imported Imported,
) error {
	return i.writer.Import(ctx, imported.Folder, imported.Allocation, imported.Image)
}
