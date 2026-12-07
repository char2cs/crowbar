package command

import (
	"context"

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
	return w.tree(ctx, CreateFolder(space, id, parent, label, index))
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
	return w.tree(ctx, MoveFolder(space, id, parent, index, working))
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
	return w.tree(ctx, ReorderFolder(space, id, index, working))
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
	return w.tree(ctx, RenameFolder(space, id, label))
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
	return w.tree(ctx, DeleteFolder(space, id, working))
}
