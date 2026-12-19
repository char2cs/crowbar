package structure

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func (m *Mover) moveOwned(
	ctx context.Context,
	tree domainfolder.Tree,
	stored domainfolder.Folder,
	req MoveFolderRequest,
) (
	moved domainfolder.Tree,
	err error,
) {
	owner := ownerOf(stored)
	rules, err := m.extensions.Constraints(ctx, owner, stored.ID)
	if err != nil {
		return domainfolder.Tree{}, fmt.Errorf("structure: move folder %s: constraints: %w", stored.ID, err)
	}
	if denied, found := deniedMove(rules); found {
		return domainfolder.Tree{}, fmt.Errorf("structure: move folder %s: %w", stored.ID, MoveRefused{Extension: owner, Reason: denied.Reason})
	}
	then, found := runMove(rules)
	if !found {
		return m.reparent(ctx, req)
	}
	if err = m.runThen(ctx, tree, stored, then, req); err != nil {
		return domainfolder.Tree{}, fmt.Errorf("structure: move folder %s: %w", stored.ID, err)
	}
	return m.settle(ctx, tree, req)
}

func (m *Mover) runThen(
	ctx context.Context,
	tree domainfolder.Tree,
	stored domainfolder.Folder,
	then shape.ConstraintRule,
	req MoveFolderRequest,
) error {
	owner := ownerOf(stored)
	values, err := json.Marshal(moveThenValues{
		ToFolderID: req.Parent,
		ToOwnedKey: ownedKeyAt(tree, req.Parent),
		Index:      req.Index,
	})
	if err != nil {
		return fmt.Errorf("values: %w", err)
	}
	call := folderCall(ctx, req.Space, stored)
	if _, err = m.extensions.Action(ctx, owner, then.Then, domain.UserOrigin(), call, string(values)); err != nil {
		return MoveRefused{Extension: owner, Reason: problem.Of(err).Message}
	}
	return nil
}

func (m *Mover) settle(
	ctx context.Context,
	tree domainfolder.Tree,
	req MoveFolderRequest,
) (
	moved domainfolder.Tree,
	err error,
) {
	target, isFolder := tree.Folder(req.Parent)
	if isFolder && !target.Owner().IsUser() {
		return m.reorder(ctx, req)
	}
	return m.reparent(ctx, req)
}

func ownedKeyAt(
	tree domainfolder.Tree,
	from string,
) string {
	nearest, found := ownedAtOrAbove(tree, from)
	if !found {
		return ""
	}
	return nearest.OwnerKey
}
