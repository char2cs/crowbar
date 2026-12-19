package structure

import (
	"context"
	"fmt"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (m *Mover) MoveFolder(
	ctx context.Context,
	req MoveFolderRequest,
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
	if stored.Parent == req.Parent {
		return m.reorder(ctx, req)
	}
	if err = m.checkFolder(held.Tree, stored, req); err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s under %s: %w", req.ID, req.Parent, err)
	}
	if stored.Owner().IsUser() {
		return m.reparent(ctx, req)
	}
	return m.moveOwned(ctx, held.Tree, stored, req)
}

func (m *Mover) checkFolder(
	layout tree.Tree,
	stored domainfolder.Folder,
	req MoveFolderRequest,
) error {
	if _, err := layout.MoveFolder(req.ID, req.Parent, req.Index, m.working); err != nil {
		return err
	}
	if err := requireOwnerOnAt(m.extensions, layout, req.Parent); err != nil {
		return err
	}
	if stored.Owner().IsUser() {
		return nil
	}
	return requireOwnerOn(m.extensions, stored)
}

func (m *Mover) reorder(
	ctx context.Context,
	req MoveFolderRequest,
) (
	layout tree.Tree,
	err error,
) {
	layout, err = m.folders.Reorder(ctx, req.Space, req.ID, req.Index, m.working)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: reorder folder %s: %w", req.ID, err)
	}
	return layout, nil
}

func (m *Mover) reparent(
	ctx context.Context,
	req MoveFolderRequest,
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
