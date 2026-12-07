package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func (w *Writer) Upsert(
	ctx context.Context,
	cmd OwnerUpsert,
) (
	folder.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}

func (w *Writer) Remove(
	ctx context.Context,
	cmd OwnerRemove,
) (
	folder.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}
