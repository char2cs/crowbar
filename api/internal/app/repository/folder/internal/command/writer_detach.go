package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func (w *Writer) Detach(
	ctx context.Context,
	space string,
	id string,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, DetachFolder{Space: space, ID: id})
}

func (w *Writer) DetachAllOf(
	ctx context.Context,
	space string,
	owner folder.Owner,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, DetachAll{Space: space, Owner: owner})
}

func (w *Writer) Reattach(
	ctx context.Context,
	space string,
	owner folder.Owner,
	key string,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, DetachReattach{Space: space, Owner: owner, Key: key})
}

func (w *Writer) DeleteEmptyOf(
	ctx context.Context,
	space string,
	owner folder.Owner,
	working threadview.Working,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, DetachDeleteEmpty{Space: space, Owner: owner, Working: working})
}
