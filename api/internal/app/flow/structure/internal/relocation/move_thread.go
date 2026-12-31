package relocation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/event"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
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
	at := destinationOf(held.Tree, req.Parent, req.Index)
	if err := m.relocate(ctx, held.Tree, record, req, at); err != nil {
		return err
	}
	return m.bringCompanions(ctx, held.Tree, req, at.Folder)
}

func (m *treeMover) relocate(
	ctx context.Context,
	layout tree.Tree,
	record agent.Thread,
	req request.MoveThread,
	at domainfolder.Placement,
) error {
	keeps, err := m.keepsCwd(ctx, layout, record, at)
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	if keeps {
		return m.placeInPlace(ctx, layout, req, at)
	}
	return m.requestMove(ctx, layout, req, at)
}

func (m *treeMover) bringCompanions(
	ctx context.Context,
	layout tree.Tree,
	req request.MoveThread,
	folderID string,
) error {
	moved := thread.ID(req.ID)
	if from, _ := layout.Placement(moved); from.Folder == folderID {
		return m.keepCompanions(ctx, layout.Companions(moved))
	}
	for _, companion := range layout.Companions(moved) {
		if err := m.bring(ctx, layout, req, companion, folderID); err != nil {
			return err
		}
	}
	return nil
}

func (m *treeMover) keepCompanions(
	ctx context.Context,
	companions []thread.ID,
) error {
	for _, companion := range companions {
		if err := m.keep(ctx, companion); err != nil {
			return err
		}
	}
	return nil
}

func (m *treeMover) keep(
	ctx context.Context,
	stays thread.ID,
) error {
	if err := m.threads.CancelMove(ctx, stays.String(), droppedBackReason); err != nil {
		return fmt.Errorf("structure: keep thread %s: %w", stays, err)
	}
	return nil
}

func (m *treeMover) bring(
	ctx context.Context,
	layout tree.Tree,
	req request.MoveThread,
	companion thread.ID,
	folderID string,
) error {
	at, _ := layout.Placement(companion)
	at.Folder = folderID
	record, err := m.records.Get(ctx, companion.String())
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", companion, err)
	}
	return m.relocate(ctx, layout, record, request.MoveThread{
		Space:     req.Space,
		ID:        companion.String(),
		Parent:    at.ParentThread.String(),
		Index:     at.Order,
		RequestID: req.RequestID + "-" + companion.String(),
	}, at)
}

func destinationOf(
	layout tree.Tree,
	parent string,
	index int,
) domainfolder.Placement {
	above, underThread := layout.Placement(thread.ID(parent))
	if underThread {
		return domainfolder.Placement{Folder: above.Folder, ParentThread: thread.ID(parent), Order: index}
	}
	return domainfolder.Placement{Folder: parent, Order: index}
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
	req request.MoveThread,
	at domainfolder.Placement,
) error {
	moved := thread.ID(req.ID)
	if _, err := layout.MoveThread(moved, at, at.Order, m.working); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	if err := m.checkDestination(layout, moved, at); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	if err := m.folders.Put(ctx, req.Space, moved, at, m.working); err != nil {
		return fmt.Errorf("structure: place thread %s: %w", req.ID, err)
	}
	return m.keep(ctx, moved)
}

func (m *treeMover) requestMove(
	ctx context.Context,
	layout tree.Tree,
	req request.MoveThread,
	at domainfolder.Placement,
) error {
	if err := m.checkRequested(layout, req, at); err != nil {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, err)
	}
	if req.RequestID == "" {
		return fmt.Errorf("structure: move thread %s: %w", req.ID, refusal.ErrRequestIDRequired)
	}
	order := req.Index
	ready, err := m.threads.Move(ctx, req.ID, ledgermove.Move{
		RequestID: req.RequestID,
		To:        at.Folder,
		ParentID:  at.ParentThread.String(),
		Order:     &order,
		By:        event.OriginKindUser,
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

func (m *treeMover) checkRequested(
	layout tree.Tree,
	req request.MoveThread,
	at domainfolder.Placement,
) error {
	moved := thread.ID(req.ID)
	if _, err := layout.MoveThread(moved, at, at.Order, rule.Quiet(rule.Never)); err != nil {
		return err
	}
	if err := m.checkDestination(layout, moved, at); err != nil {
		return err
	}
	target, isFolder := layout.Folder(at.Folder)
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
