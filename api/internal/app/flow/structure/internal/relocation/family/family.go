package family

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const back = "-back"

type Family struct {
	moves Moves
}

func New(
	moves Moves,
) Family {
	return Family{moves: moves}
}

func (f Family) Heading(
	ctx context.Context,
	layout tree.Tree,
	id thread.ID,
) (
	to Heading,
	err error,
) {
	latest, _, err := f.moves.Latest(ctx, id.String())
	if err != nil {
		return Heading{}, fmt.Errorf("structure: where thread %s goes: %w", id, err)
	}
	placed, _ := layout.Placement(id)
	to = Heading{ID: id, Folder: placed.Folder, Move: latest}
	if latest.Open() {
		to.Folder = latest.To
	}
	return to, nil
}

func (f Family) Followers(
	ctx context.Context,
	layout tree.Tree,
	leader Heading,
) (
	followers []Heading,
	err error,
) {
	stands, _ := layout.Placement(leader.ID)
	return f.members(ctx, layout, leader.ID, func(member Heading) bool {
		return member.Folder == stands.Folder || member.wentWith(layout, leader)
	})
}

func (f Family) Sent(
	ctx context.Context,
	layout tree.Tree,
	leader Heading,
) (
	sent []Heading,
	err error,
) {
	return f.members(ctx, layout, leader.ID, func(member Heading) bool {
		return member.wentWith(layout, leader)
	})
}

func (f Family) members(
	ctx context.Context,
	layout tree.Tree,
	leader thread.ID,
	belongs func(member Heading) bool,
) (
	members []Heading,
	err error,
) {
	for _, id := range layout.ThreadSubtree(leader)[1:] {
		member, err := f.Heading(ctx, layout, id)
		if err != nil {
			return nil, err
		}
		if belongs(member) {
			members = append(members, member)
		}
	}
	return members, nil
}

func Errand(
	requestID string,
	member thread.ID,
) string {
	return requestID + "-" + member.String()
}

func ErrandBack(
	sent ledgermove.Move,
) string {
	return sent.RequestID + back
}
