package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func (w *Writer) Create(
	ctx context.Context,
	space string,
	id string,
	parent string,
	label string,
	index int,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, CreateFolder(space, id, parent, label, index))
}

func (w *Writer) Move(
	ctx context.Context,
	space string,
	id string,
	parent string,
	index int,
	working threadview.Working,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, MoveFolder(space, id, parent, index, working))
}

func (w *Writer) Reorder(
	ctx context.Context,
	space string,
	id string,
	index int,
	working threadview.Working,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, ReorderFolder(space, id, index, working))
}

func (w *Writer) Rename(
	ctx context.Context,
	space string,
	id string,
	label string,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, RenameFolder(space, id, label))
}

func (w *Writer) Delete(
	ctx context.Context,
	space string,
	id string,
	working threadview.Working,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, DeleteFolder(space, id, working))
}
