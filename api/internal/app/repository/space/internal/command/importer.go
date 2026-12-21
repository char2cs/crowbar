package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Importer struct {
	commands *Executor[store.Tx]
}

func (i *Importer) Import(
	ctx context.Context,
	imported space.Space,
) error {
	return i.commands.Import(ctx, imported)
}

func NewImporter(
	rows *store.Store,
) *Importer {
	return &Importer{commands: New(rows)}
}
