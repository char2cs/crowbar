package command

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
	cmd ownerpkg.Upsert,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}

func (w *Writer) SetOptions(
	ctx context.Context,
	cmd ownerpkg.SetOptions,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}

func (w *Writer) Remove(
	ctx context.Context,
	cmd ownerpkg.Remove,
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
	return w.tree(ctx, detach.Folder{Space: space, ID: id})
}

func (w *Writer) DetachAllOf(
	ctx context.Context,
	space string,
	owner folder.Owner,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, detach.All{Space: space, Owner: owner})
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
	return w.tree(ctx, detach.Reattach{Space: space, Owner: owner, Key: key})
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
	return w.tree(ctx, detach.DeleteEmpty{Space: space, Owner: owner, Working: working})
}
