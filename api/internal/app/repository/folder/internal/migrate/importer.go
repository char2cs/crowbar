package migrate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
)

type Importer struct {
	writer *command.Writer
}

func NewImporter(
	writer *command.Writer,
) *Importer {
	return &Importer{writer: writer}
}

func (i *Importer) Import(
	ctx context.Context,
	imported Imported,
) error {
	return i.writer.Import(ctx, imported.Folder, imported.Allocation, imported.Image)
}
