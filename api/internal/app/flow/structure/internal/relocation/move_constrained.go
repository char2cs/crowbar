package relocation

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/event"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func (m *treeMover) moveOwned(
	ctx context.Context,
	layout tree.Tree,
	stored domainfolder.Folder,
	req request.MoveFolder,
) (
	moved tree.Tree,
	err error,
) {
	owner := rule.OwnerOf(stored)
	rules, err := m.extensions.Constraints(ctx, owner, stored.ID)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: constraints: %w", stored.ID, err)
	}
	if denied, found := rule.DeniedMove(rules); found {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: %w", stored.ID, refusal.MoveRefused{Extension: owner, Reason: denied.Reason})
	}
	then, found := rule.RunMove(rules)
	if !found {
		return m.reparent(ctx, req)
	}
	if err = m.runThen(ctx, layout, stored, then, req); err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: %w", stored.ID, err)
	}
	return m.settle(ctx, layout, req)
}

func (m *treeMover) runThen(
	ctx context.Context,
	layout tree.Tree,
	stored domainfolder.Folder,
	then shape.ConstraintRule,
	req request.MoveFolder,
) error {
	owner := rule.OwnerOf(stored)
	values, err := json.Marshal(moveThenValues{
		ToFolderID: req.Parent,
		ToOwnedKey: ownedKeyAt(layout, req.Parent),
		Index:      req.Index,
	})
	if err != nil {
		return fmt.Errorf("values: %w", err)
	}
	held, err := m.spaces.Get(ctx, req.Space)
	if err != nil {
		return fmt.Errorf("space %s: %w", req.Space, err)
	}
	call := rule.FolderCall(ctx, req.Space, stored)
	call.SpaceRoot = held.Root
	if _, err = m.actions.Action(ctx, owner, then.Then, event.UserOrigin(), call, string(values)); err != nil {
		return refusal.MoveRefused{Extension: owner, Reason: problem.Of(err).Message}
	}
	return nil
}

func (m *treeMover) settle(
	ctx context.Context,
	layout tree.Tree,
	req request.MoveFolder,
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
	nearest, found := layout.NearestOwned(from)
	if !found {
		return ""
	}
	return nearest.OwnerKey
}
