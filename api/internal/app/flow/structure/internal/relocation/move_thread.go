package relocation

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const droppedBackReason = "dropped back"

func (m *treeMover) MoveThread(
	ctx context.Context,
	req request.MoveThread,
) error {
	held, err := m.folders.Tree(ctx, req.Space)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: tree: %w", req.ID, err)
	}
	moved := thread.ID(req.ID)
	if _, placed := held.Tree.Placement(moved); !placed {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, problem.ErrNotFound)
	}
	record, err := m.records.Get(ctx, req.ID)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	to, err := m.errandOf(ctx, held.Tree, req)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	leader, err := m.family.Heading(ctx, held.Tree, moved)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	followers, err := m.family.Followers(ctx, held.Tree, leader)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	if err := m.relocate(ctx, held.Tree, record, to); err != nil {
		return err
	}
	if err := m.waits.LetIn(ctx, req.Space, to.at.Parent(), req.ID, to.Following); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	stands, _ := held.Tree.Placement(moved)
	if slices.Contains([]string{stands.Folder, leader.Folder}, to.at.Folder) {
		return nil
	}
	return m.bringAll(ctx, held.Tree, to, followers)
}

func (m *treeMover) errandOf(
	ctx context.Context,
	layout tree.Tree,
	req request.MoveThread,
) (
	to errand,
	err error,
) {
	to = errand{MoveThread: req, at: domainfolder.Placement{Folder: req.Parent, Order: req.Index}}
	above := thread.ID(req.Parent)
	if _, underThread := layout.Placement(above); !underThread {
		return to.seenIn(layout), nil
	}
	parent, err := m.family.Heading(ctx, layout, above)
	if err != nil {
		return errand{}, err
	}
	to.at.Folder, to.at.ParentThread = parent.Folder, above
	if parent.Move.Open() {
		to.with = above
	}
	return to.seenIn(layout), nil
}

func (m *treeMover) relocate(
	ctx context.Context,
	layout tree.Tree,
	record agent.Thread,
	to errand,
) error {
	keeps, err := m.keepsCwd(ctx, layout, record, to.at)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", to.ID, err)
	}
	if keeps {
		return m.placeInPlace(ctx, layout, to)
	}
	return m.requestMove(ctx, layout, to)
}

func (m *treeMover) keepsCwd(
	ctx context.Context,
	layout tree.Tree,
	record agent.Thread,
	at domainfolder.Placement,
) (
	keeps bool,
	err error,
) {
	destination, err := m.destinationCwd(ctx, layout, record.SpaceID, at)
	if err != nil {
		return false, err
	}
	return record.Cwd != "" && record.Cwd == destination, nil
}

func (m *treeMover) destinationCwd(
	ctx context.Context,
	layout tree.Tree,
	spaceID string,
	at domainfolder.Placement,
) (
	cwd string,
	err error,
) {
	cwd = layout.PathOf(at.Folder)
	if cwd != "" {
		return cwd, nil
	}
	held, err := m.spaces.Get(ctx, spaceID)
	if err != nil {
		return "", fmt.Errorf("space %s: %w", spaceID, err)
	}
	return held.Root, nil
}

func (m *treeMover) placeInPlace(
	ctx context.Context,
	layout tree.Tree,
	to errand,
) error {
	if _, err := layout.MoveThread(to.thread(), to.at, to.at.Order); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", to.ID, err)
	}
	if err := m.checkDestination(layout, to.thread(), to.at); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", to.ID, err)
	}
	if err := m.withdraw(ctx, layout, to.thread(), droppedBackReason); err != nil {
		return fmt.Errorf("structure: keep thread %s: %w", to.ID, err)
	}
	landed, err := m.movedMeanwhile(ctx, layout, to)
	if err != nil {
		return err
	}
	if landed {
		return m.requestMove(ctx, layout, to)
	}
	if err := m.folders.Put(ctx, to.Space, to.thread(), to.drop()); err != nil {
		return fmt.Errorf("structure: place thread %s: %w", to.ID, err)
	}
	return nil
}

func (m *treeMover) movedMeanwhile(
	ctx context.Context,
	layout tree.Tree,
	to errand,
) (
	moved bool,
	err error,
) {
	record, err := m.records.Get(ctx, to.ID)
	if err != nil {
		return false, fmt.Errorf("structure: move thread %s: %w", to.ID, err)
	}
	keeps, err := m.keepsCwd(ctx, layout, record, to.at)
	if err != nil {
		return false, fmt.Errorf("structure: move thread %s: %w", to.ID, err)
	}
	return !keeps, nil
}

func (m *treeMover) requestMove(
	ctx context.Context,
	layout tree.Tree,
	to errand,
) error {
	if err := m.checkRequested(layout, to); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", to.ID, err)
	}
	if to.RequestID == "" {
		return fmt.Errorf("structure: move thread %s: %w", to.ID, refusal.ErrRequestIDRequired)
	}
	if from, _ := layout.Placement(to.thread()); from.Folder == to.at.Folder {
		if err := m.withdraw(ctx, layout, to.thread(), droppedBackReason); err != nil {
			return fmt.Errorf("structure: keep thread %s: %w", to.ID, err)
		}
	}
	ready, err := m.threads.Move(ctx, to.ID, to.move())
	if err != nil {
		return fmt.Errorf("structure: request move of thread %s: %w", to.ID, err)
	}
	if !ready {
		return nil
	}
	if err = m.threads.ApplyMove(ctx, to.ID, to.RequestID, ""); err != nil {
		return fmt.Errorf("structure: apply move of thread %s: %w", to.ID, err)
	}
	return nil
}

func (m *treeMover) checkRequested(
	layout tree.Tree,
	to errand,
) error {
	if _, err := layout.MoveThread(to.thread(), to.at, to.at.Order); err != nil {
		return err
	}
	if err := m.checkDestination(layout, to.thread(), to.at); err != nil {
		return err
	}
	target, isFolder := layout.Folder(to.at.Folder)
	if isFolder && target.State.Kind == domainfolder.StateFailed {
		return refusal.ErrMoveElsewhere
	}
	return nil
}

func (m *treeMover) checkDestination(
	layout tree.Tree,
	moved thread.ID,
	at domainfolder.Placement,
) error {
	if err := rule.RequireOwnerOnAt(m.owners, layout, at.Folder); err != nil {
		return err
	}
	held, _ := layout.Placement(moved)
	if held.Parent() == at.Parent() {
		return nil
	}
	owned, found := layout.NearestOwned(at.Folder)
	checkedOut := !found || owned.Parent == "" || owned.Path != ""
	if checkedOut {
		return nil
	}
	if from, _ := layout.NearestOwned(held.Folder); from.ID != owned.ID {
		return refusal.ErrCheckoutMissing
	}
	return nil
}
