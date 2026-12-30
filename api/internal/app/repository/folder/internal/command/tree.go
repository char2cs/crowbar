package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (w *Writer) Create(
	ctx context.Context,
	space string,
	id string,
	parent string,
	label string,
	index int,
) (
	domaintree.Tree,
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
	working threadview.Working,
) (
	domaintree.Tree,
	error,
) {
	return w.tree(ctx, tree.MoveFolder(space, id, parent, index, working))
}

func (w *Writer) Reorder(
	ctx context.Context,
	space string,
	id string,
	index int,
	working threadview.Working,
) (
	domaintree.Tree,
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
	domaintree.Tree,
	error,
) {
	return w.tree(ctx, tree.RenameFolder(space, id, label))
}

func (w *Writer) Delete(
	ctx context.Context,
	space string,
	id string,
	working threadview.Working,
) (
	domaintree.Tree,
	error,
) {
	return w.tree(ctx, tree.DeleteFolder(space, id, working))
}

func (w *Writer) MarkRemoving(
	ctx context.Context,
	space string,
	id string,
) (
	domaintree.Tree,
	error,
) {
	return w.tree(ctx, tree.MarkRemoving(space, id))
}

func (w *Writer) UnmarkRemoving(
	ctx context.Context,
	space string,
	id string,
) (
	domaintree.Tree,
	error,
) {
	return w.tree(ctx, tree.UnmarkRemoving(space, id))
}

func (w *Writer) Lift(
	ctx context.Context,
	space string,
	id string,
	kept []domainthread.ID,
	was domaintree.Tree,
) (
	domaintree.Tree,
	error,
) {
	return w.tree(ctx, tree.Lift(space, id, kept, was))
}

func (w *Writer) RemoveSubtree(
	ctx context.Context,
	space string,
	id string,
	doomed []domainthread.ID,
) (
	domaintree.Tree,
	error,
) {
	return w.tree(ctx, tree.RemoveSubtree(space, id, doomed))
}
