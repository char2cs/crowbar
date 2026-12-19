package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func (w *Writer) Upsert(
	ctx context.Context,
	cmd OwnerUpsert,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}

func (w *Writer) Remove(
	ctx context.Context,
	cmd OwnerRemove,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}
