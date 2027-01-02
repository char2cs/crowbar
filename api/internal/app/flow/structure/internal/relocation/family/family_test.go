package family_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation/family"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

var errBoom = errors.New("boom")

type latest map[string]ledgermove.Move

func (l latest) Latest(
	_ context.Context,
	id string,
) (
	move ledgermove.Move,
	found bool,
	err error,
) {
	move, found = l[id]
	if id == "broken" {
		return move, found, errBoom
	}
	return move, found, nil
}

func home(
	members ...thread.ID,
) tree.Tree {
	placements := map[thread.ID]folder.Placement{"parent": {Folder: "a"}}
	for _, id := range members {
		placements[id] = folder.Placement{Folder: "a", ParentThread: "parent"}
	}
	return tree.Load("s1", []folder.Folder{{ID: "a", Space: "s1"}, {ID: "b", Space: "s1"}}, placements)
}

func TestHeading_IsWhereAThreadWaitsToGoOrElseWhereItStands(t *testing.T) {
	tests := map[string]struct {
		move ledgermove.Move
		want string
	}{
		"it stays":         {ledgermove.Move{}, "a"},
		"it waits":         {ledgermove.Move{Phase: ledgermove.Requested, To: "b"}, "b"},
		"it landed before": {ledgermove.Move{Phase: ledgermove.Done, To: "b"}, "a"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			to, err := family.New(latest{"parent": tc.move}).Heading(t.Context(), home(), "parent")

			require.NoError(t, err)
			assert.Equal(t, tc.want, to.Folder)
		})
	}
}

func TestFollowers_AreThoseWhoStandOrGoWithTheLeader(t *testing.T) {
	moves := latest{
		"follows": {Phase: ledgermove.Requested, To: "b", With: "parent"},
		"leaves":  {Phase: ledgermove.Requested, To: "b"},
	}
	leader := family.Heading{ID: "parent", Folder: "b", Move: ledgermove.Move{Phase: ledgermove.Requested, To: "b"}}
	built := family.New(moves)
	layout := home("follows", "leaves", "stays")

	followers, err := built.Followers(t.Context(), layout, leader)
	require.NoError(t, err)
	sent, err := built.Sent(t.Context(), layout, leader)
	require.NoError(t, err)

	assert.ElementsMatch(t, []thread.ID{"follows", "stays"}, ids(followers))
	assert.ElementsMatch(t, []thread.ID{"follows"}, ids(sent))
}

func ids(
	members []family.Heading,
) (
	all []thread.ID,
) {
	for _, member := range members {
		all = append(all, member.ID)
	}
	return all
}

func TestFollowers_AMoveThatCannotBeReadIsReported(t *testing.T) {
	_, err := family.New(latest{}).Followers(t.Context(), home("broken"), family.Heading{ID: "parent"})

	require.ErrorIs(t, err, errBoom)
}

func TestErrand_NamesTheMemberAndItsWayBack(t *testing.T) {
	sent := family.Errand("r1", "child")

	assert.Equal(t, "r1-child", sent)
	assert.Equal(t, "r1-child-back", family.ErrandBack(ledgermove.Move{RequestID: sent}))
}
