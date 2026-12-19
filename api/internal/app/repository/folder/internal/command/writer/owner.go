package writer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/detach"
	ownerpkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func (w *Writer) Upsert(
	ctx context.Context,
	cmd ownerpkg.OwnerUpsert,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}

func (w *Writer) Remove(
	ctx context.Context,
	cmd ownerpkg.OwnerRemove,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}

func (w *Writer) Detach(
	ctx context.Context,
	space string,
	id string,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, detach.DetachFolder{Space: space, ID: id})
}

func (w *Writer) DetachAllOf(
	ctx context.Context,
	space string,
	owner folder.Owner,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, detach.DetachAll{Space: space, Owner: owner})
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
	return w.tree(ctx, detach.DetachReattach{Space: space, Owner: owner, Key: key})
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
	return w.tree(ctx, detach.DetachDeleteEmpty{Space: space, Owner: owner, Working: working})
}
