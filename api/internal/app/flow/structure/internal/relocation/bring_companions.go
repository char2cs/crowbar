package relocation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (m *treeMover) BringCompanions(
	ctx context.Context,
	req request.BringCompanions,
) error {
	held, err := m.folders.Tree(ctx, req.Space)
	if err != nil {
		return fmt.Errorf("structure: bring companions of thread %s: tree: %w", req.Thread, err)
	}
	return m.bringAll(ctx, held.Tree, req)
}

func (m *treeMover) bringAll(
	ctx context.Context,
	layout tree.Tree,
	req request.BringCompanions,
) error {
	moved := thread.ID(req.Thread)
	if from, _ := layout.Placement(moved); from.Folder == req.Folder {
		return nil
	}
	for _, companion := range layout.Companions(moved) {
		if err := m.bring(ctx, layout, req, companion); err != nil {
			return err
		}
	}
	return nil
}

func (m *treeMover) bring(
	ctx context.Context,
	layout tree.Tree,
	req request.BringCompanions,
	companion thread.ID,
) error {
	record, err := m.records.Get(ctx, companion.String())
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", companion, err)
	}
	at, _ := layout.Placement(companion)
	at.Folder = req.Folder
	at.Order = layout.Position(companion.String())
	return m.relocate(ctx, layout, record, request.MoveThread{
		Space:     req.Space,
		ID:        companion.String(),
		Parent:    at.ParentThread.String(),
		Index:     at.Order,
		RequestID: req.RequestID + "-" + companion.String(),
	}, at)
}
