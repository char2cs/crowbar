package structure

import (
	"context"
	"encoding/json"
	"fmt"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func (m *Mover) moveOwned(
	ctx context.Context,
	layout tree.Tree,
	stored domainfolder.Folder,
	req MoveFolderRequest,
) (
	moved tree.Tree,
	err error,
) {
	owner := ownerOf(stored)
	rules, err := m.extensions.Constraints(ctx, owner, stored.ID)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: constraints: %w", stored.ID, err)
	}
	if denied, found := deniedMove(rules); found {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: %w", stored.ID, MoveRefused{Extension: owner, Reason: denied.Reason})
	}
	then, found := runMove(rules)
	if !found {
		return m.reparent(ctx, req)
	}
	if err = m.runThen(ctx, layout, stored, then, req); err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: %w", stored.ID, err)
	}
	return m.settle(ctx, layout, req)
}

func (m *Mover) runThen(
	ctx context.Context,
	layout tree.Tree,
	stored domainfolder.Folder,
	then shape.ConstraintRule,
	req MoveFolderRequest,
) error {
	owner := ownerOf(stored)
	values, err := json.Marshal(moveThenValues{
		ToFolderID: req.Parent,
		ToOwnedKey: ownedKeyAt(layout, req.Parent),
		Index:      req.Index,
	})
	if err != nil {
		return fmt.Errorf("values: %w", err)
	}
	call := folderCall(ctx, req.Space, stored)
	if _, err = m.extensions.Action(ctx, owner, then.Then, origin.UserOrigin(), call, string(values)); err != nil {
		return MoveRefused{Extension: owner, Reason: problem.Of(err).Message}
	}
	return nil
}

func (m *Mover) settle(
	ctx context.Context,
	layout tree.Tree,
	req MoveFolderRequest,
) (
	moved tree.Tree,
	err error,
) {
	target, isFolder := layout.Folder(req.Parent)
	if isFolder && !target.Owner().IsUser() {
		return m.reorder(ctx, req)
	}
	return m.reparent(ctx, req)
}

func ownedKeyAt(
	layout tree.Tree,
	from string,
) string {
	nearest, found := ownedAtOrAbove(layout, from)
	if !found {
		return ""
	}
	return nearest.OwnerKey
}
