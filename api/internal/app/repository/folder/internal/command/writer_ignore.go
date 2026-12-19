package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func (w *Writer) SetIgnorePatterns(
	ctx context.Context,
	cmd IgnoreSet,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}
