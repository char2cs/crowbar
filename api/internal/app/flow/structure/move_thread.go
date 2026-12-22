package structure

import (
	"context"
	"fmt"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func (m *Mover) MoveThread(
	ctx context.Context,
	req MoveThreadRequest,
) error {
	held, err := m.folders.Tree(ctx, req.Space)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: tree: %w", req.ID, err)
	}
	thread := thread.ID(req.ID)
	if _, placed := held.Tree.Placement(thread); !placed {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, problem.ErrNotFound)
	}
	record, err := m.threads.Get(ctx, req.ID)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	at := destinationOf(held.Tree, req.Parent, req.Index)
	keeps, err := m.keepsCwd(ctx, held.Tree, record, at)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	if keeps {
		return m.placeInPlace(ctx, held.Tree, req, at)
	}
	return m.requestMove(ctx, held.Tree, req, at)
}

func destinationOf(
	tree tree.Tree,
	parent string,
	index int,
) domainfolder.Placement {
	above, underThread := tree.Placement(thread.ID(parent))
	if underThread {
		return domainfolder.Placement{Folder: above.Folder, ParentThread: thread.ID(parent), Order: index}
	}
	return domainfolder.Placement{Folder: parent, Order: index}
}

func (m *Mover) keepsCwd(
	ctx context.Context,
	tree tree.Tree,
	record agent.Thread,
	at domainfolder.Placement,
) (
	keeps bool,
	err error,
) {
	destination, err := m.destinationCwd(ctx, tree, record.SpaceID, at)
	if err != nil {
		return false, err
	}
	return record.Cwd != "" && record.Cwd == destination, nil
}

func (m *Mover) destinationCwd(
	ctx context.Context,
	tree tree.Tree,
	spaceID string,
	at domainfolder.Placement,
) (
	cwd string,
	err error,
) {
	cwd = inheritedPath(tree, at.Folder)
	if cwd != "" {
		return cwd, nil
	}
	held, err := m.spaces.Get(ctx, spaceID)
	if err != nil {
		return "", fmt.Errorf("space %s: %w", spaceID, err)
	}
	return held.Root, nil
}

func (m *Mover) placeInPlace(
	ctx context.Context,
	tree tree.Tree,
	req MoveThreadRequest,
	at domainfolder.Placement,
) error {
	thread := thread.ID(req.ID)
	if _, err := tree.MoveThread(thread, at, at.Order, m.working); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	if err := requireOwnerOnAt(m.extensions, tree, at.Folder); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	if err := m.places.Place(ctx, req.Space, thread, at, m.working); err != nil {
		return fmt.Errorf("structure: place thread %s: %w", req.ID, err)
	}
	return nil
}

func (m *Mover) requestMove(
	ctx context.Context,
	tree tree.Tree,
	req MoveThreadRequest,
	at domainfolder.Placement,
) error {
	if err := m.checkRequested(tree, req, at); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	order := req.Index
	ready, err := m.threads.Move(ctx, req.ID, ledgermove.Move{
		RequestID: req.RequestID,
		To:        at.Folder,
		ParentID:  at.ParentThread.String(),
		Order:     &order,
		By:        origin.OriginKindUser,
	})
	if err != nil {
		return fmt.Errorf("structure: request move of thread %s: %w", req.ID, err)
	}
	if !ready {
		return nil
	}
	if err = m.threads.ApplyMove(ctx, req.ID, req.RequestID, ""); err != nil {
		return fmt.Errorf("structure: apply move of thread %s: %w", req.ID, err)
	}
	return nil
}

func (m *Mover) checkRequested(
	tree tree.Tree,
	req MoveThreadRequest,
	at domainfolder.Placement,
) error {
	thread := thread.ID(req.ID)
	if _, err := tree.MoveThread(thread, at, at.Order, ruleQuiet(never)); err != nil {
		return err
	}
	if err := requireOwnerOnAt(m.extensions, tree, at.Folder); err != nil {
		return err
	}
	target, isFolder := tree.Folder(at.Folder)
	if isFolder && target.State.Kind == domainfolder.StateFailed {
		return ErrMoveElsewhere
	}
	return nil
}
