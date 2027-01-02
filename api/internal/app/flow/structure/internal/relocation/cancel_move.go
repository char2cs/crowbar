package relocation

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation/family"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (m *treeMover) CancelMove(
	ctx context.Context,
	id string,
	reason string,
) error {
	record, err := m.records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("structure: cancel move of thread %s: %w", id, err)
	}
	held, err := m.folders.Tree(ctx, record.SpaceID)
	if err != nil {
		return fmt.Errorf("structure: cancel move of thread %s: tree: %w", id, err)
	}
	if err = m.withdraw(ctx, held.Tree, thread.ID(id), reason); err != nil {
		return fmt.Errorf("structure: cancel move of thread %s: %w", id, err)
	}
	return nil
}

func (m *treeMover) CallBack(
	ctx context.Context,
	id string,
	failed ledgermove.Move,
) error {
	record, err := m.records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("structure: call back what went with thread %s: %w", id, err)
	}
	held, err := m.folders.Tree(ctx, record.SpaceID)
	if err != nil {
		return fmt.Errorf("structure: call back what went with thread %s: tree: %w", id, err)
	}
	leader := family.Heading{ID: thread.ID(id), Move: failed}
	sent, err := m.family.Sent(ctx, held.Tree, leader)
	if err != nil {
		return err
	}
	ahead := slices.DeleteFunc(sent, func(member family.Heading) bool {
		return member.Move.Open()
	})
	return m.callBack(ctx, held.Tree, leader, ahead, failed.Reason)
}

func (m *treeMover) withdraw(
	ctx context.Context,
	layout tree.Tree,
	id thread.ID,
	reason string,
) error {
	leader, err := m.family.Heading(ctx, layout, id)
	if err != nil {
		return err
	}
	withdrawn, err := m.threads.CancelMove(ctx, id.String(), ledgermove.Withdrawal{Reason: reason})
	if err != nil || withdrawn == "" {
		return err
	}
	sent, err := m.family.Sent(ctx, layout, leader)
	if err != nil {
		return err
	}
	return m.callBack(ctx, layout, leader, sent, reason)
}

func (m *treeMover) callBack(
	ctx context.Context,
	layout tree.Tree,
	leader family.Heading,
	sent []family.Heading,
	reason string,
) (
	err error,
) {
	home, _ := layout.Placement(leader.ID)
	for _, member := range sent {
		err = errors.Join(err, m.callBackOne(ctx, layout, member, home.Folder, reason))
	}
	if err != nil {
		return fmt.Errorf("structure: call back what went along: %w", err)
	}
	return nil
}

func (m *treeMover) callBackOne(
	ctx context.Context,
	layout tree.Tree,
	member family.Heading,
	home string,
	reason string,
) error {
	if member.Move.Open() {
		_, err := m.threads.CancelMove(ctx, member.ID.String(), ledgermove.Withdrawal{
			RequestID: member.Move.RequestID,
			Reason:    reason,
		})
		return err
	}
	return m.send(ctx, layout, member.ID, errand{
		MoveThread: request.MoveThread{Space: layout.Space(), RequestID: family.ErrandBack(member.Move)},
		at:         domainfolder.Placement{Folder: home},
	})
}

func (m *treeMover) bringAll(
	ctx context.Context,
	layout tree.Tree,
	to errand,
	followers []family.Heading,
) error {
	for _, follower := range followers {
		err := m.send(ctx, layout, follower.ID, errand{
			MoveThread: request.MoveThread{Space: to.Space, RequestID: family.Errand(to.RequestID, follower.ID)},
			at:         domainfolder.Placement{Folder: to.at.Folder},
			with:       to.thread(),
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *treeMover) send(
	ctx context.Context,
	layout tree.Tree,
	member thread.ID,
	to errand,
) error {
	record, err := m.records.Get(ctx, member.String())
	if err != nil {
		return fmt.Errorf("structure: move thread %s: %w", member, err)
	}
	stands, _ := layout.Placement(member)
	to.ID, to.at.ParentThread = member.String(), stands.ParentThread
	to.at.Order = slices.IndexFunc(layout.Drawn(stands.Parent()), func(item row.Row) bool {
		return item.ID == to.ID
	})
	return m.relocate(ctx, layout, record, to.seenIn(layout))
}
