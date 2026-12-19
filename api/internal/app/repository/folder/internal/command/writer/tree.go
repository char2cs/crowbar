package writer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func (w *Writer) Create(
	ctx context.Context,
	space string,
	id string,
	parent string,
	label string,
	index int,
) (
	folder.Tree,
	error,
) {
	return w.tree(ctx, tree.CreateFolder(space, id, parent, label, index))
}

func (w *Writer) Move(
	ctx context.Context,
	space string,
	id string,
	parent string,
	index int,
	working folder.Working,
) (
	folder.Tree,
	error,
) {
	return w.tree(ctx, tree.MoveFolder(space, id, parent, index, working))
}

func (w *Writer) Reorder(
	ctx context.Context,
	space string,
	id string,
	index int,
	working folder.Working,
) (
	folder.Tree,
	error,
) {
	return w.tree(ctx, tree.ReorderFolder(space, id, index, working))
}

func (w *Writer) Rename(
	ctx context.Context,
	space string,
	id string,
	label string,
) (
	folder.Tree,
	error,
) {
	return w.tree(ctx, tree.RenameFolder(space, id, label))
}

func (w *Writer) Delete(
	ctx context.Context,
	space string,
	id string,
	working folder.Working,
) (
	folder.Tree,
	error,
) {
	return w.tree(ctx, tree.DeleteFolder(space, id, working))
}
