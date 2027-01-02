package relocation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (m *treeMover) MoveFolder(
	ctx context.Context,
	req request.MoveFolder,
) (
	layout tree.Tree,
	err error,
) {
	held, err := m.folders.Tree(ctx, req.Space)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: tree: %w", req.ID, err)
	}
	stored, found := held.Tree.Folder(req.ID)
	if !found {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: %w", req.ID, problem.ErrNotFound)
	}
	at, err := held.Tree.Landing(req.ID, req.Parent)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s under %s: %w", req.ID, req.Parent, err)
	}
	_, changesHolder := newHolder(held.Tree, stored, at.Folder)
	if held.Tree.StaysUnder(req.ID, req.Parent) && !changesHolder {
		return m.write(ctx, req)
	}
	if err = m.checkFolder(held.Tree, stored, req, at.Folder); err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s under %s: %w", req.ID, req.Parent, err)
	}
	if stored.Owner().IsUser() {
		return m.write(ctx, req)
	}
	return m.moveOwned(ctx, held.Tree, stored, req, at.Folder)
}

func newHolder(
	layout tree.Tree,
	stored domainfolder.Folder,
	landing string,
) (
	holder domainfolder.Folder,
	changes bool,
) {
	from, _ := layout.NearestOwned(stored.Parent)
	holder, _ = layout.NearestOwned(landing)
	return holder, from.ID != holder.ID
}

func (m *treeMover) checkFolder(
	layout tree.Tree,
	stored domainfolder.Folder,
	req request.MoveFolder,
	landing string,
) error {
	if _, err := layout.MoveFolder(req.ID, req.Parent, req.Index, m.working); err != nil {
		return err
	}
	if err := rule.RequireOwnerOnAt(m.owners, layout, landing); err != nil {
		return err
	}
	if stored.Owner().IsUser() {
		return nil
	}
	return rule.RequireOwnerOn(m.owners, stored)
}

func (m *treeMover) write(
	ctx context.Context,
	req request.MoveFolder,
) (
	layout tree.Tree,
	err error,
) {
	layout, err = m.folders.Move(ctx, req.Space, req.ID, req.Parent, req.Index, m.working)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s under %s: %w", req.ID, req.Parent, err)
	}
	return layout, nil
}
