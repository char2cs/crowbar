package relocation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type village struct {
	*moveWorld

	t       *testing.T
	records map[string]agent.Thread
	books   map[string]*ledgermove.Book
	works   map[string]bool
}

func newVillage(
	t *testing.T,
	placements map[thread.ID]domainfolder.Placement,
	working ...string,
) (
	v *village,
) {
	t.Helper()
	v = &village{
		moveWorld: newMoveWorld([]domainfolder.Folder{
			atPath(ownedBy("a", "", gitOwner, "a"), "/a"),
			atPath(ownedBy("b", "", gitOwner, "b"), "/b"),
			atPath(ownedBy("c", "", gitOwner, "c"), "/c"),
		}, placements),
		t:       t,
		records: map[string]agent.Thread{},
		books:   map[string]*ledgermove.Book{},
		works:   map[string]bool{},
	}
	for id, at := range placements {
		v.records[id.String()] = agent.Thread{ID: id.String(), SpaceID: spaceID, Cwd: "/" + at.Folder}
		v.books[id.String()] = &ledgermove.Book{}
	}
	for _, id := range working {
		v.works[id] = true
	}
	return v
}

func (v *village) mover() relocation.Mover {
	return relocation.New(v.repo, v, v, v.spaces, v.extensions, v.extensions, v.extensions, v, v.working)
}

func (v *village) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return v.records[id], nil
}

func (v *village) note(
	id string,
	move ledgermove.Move,
) {
	v.t.Helper()
	row, err := ledgerrow.NewRow(ledgerrow.KindMove, "", "", move)
	require.NoError(v.t, err)
	v.books[id].Apply(row)
}

func (v *village) Move(
	_ context.Context,
	id string,
	move ledgermove.Move,
) (
	ready bool,
	err error,
) {
	move.Phase = ledgermove.Requested
	v.note(id, move)
	return !v.works[id], nil
}

func (v *village) ApplyMove(
	ctx context.Context,
	id string,
	_ string,
	_ string,
) error {
	move, _ := v.books[id].Pending()
	if err := v.repo.Put(ctx, spaceID, thread.ID(id), move.Drop()); err != nil {
		return err
	}
	v.records[id] = agent.Thread{ID: id, SpaceID: spaceID, Cwd: "/" + move.To}
	move.Phase, move.ToDir = ledgermove.Done, "/"+move.To
	v.note(id, move)
	return nil
}

func (v *village) CancelMove(
	_ context.Context,
	id string,
	withdrawal ledgermove.Withdrawal,
) (
	withdrawn string,
	err error,
) {
	move, waits := v.books[id].Pending()
	if !waits || !withdrawal.Concerns(move) {
		return "", nil
	}
	v.fail(id)
	return move.RequestID, nil
}

func (v *village) fail(
	id string,
) {
	v.t.Helper()
	move, _ := v.books[id].Pending()
	v.note(id, ledgermove.Move{Phase: ledgermove.Cancelled, RequestID: move.RequestID})
}

func (v *village) Latest(
	_ context.Context,
	id string,
) (
	move ledgermove.Move,
	found bool,
	err error,
) {
	move, found = v.books[id].Latest()
	return move, found, nil
}

func (v *village) LetIn(
	_ context.Context,
	_ string,
	parent string,
	row string,
	following []string,
) error {
	for id, book := range v.books {
		move, waits := book.Pending()
		beside := waits && id != row && move.Placement().Parent() == parent
		if beside {
			v.note(id, move.LettingIn(row, following))
		}
	}
	return nil
}

func (v *village) drop(
	id string,
	parent string,
	following ...string,
) {
	v.t.Helper()
	require.NoError(v.t, v.mover().MoveThread(v.t.Context(), request.MoveThread{
		Space: spaceID, ID: id, Parent: parent, Index: len(v.level(parent)), Following: following,
		RequestID: "to-" + parent + "-" + id,
	}))
}

type dropped struct {
	id        string
	following []string
}

func (v *village) dropAll(
	drops []dropped,
) {
	v.t.Helper()
	for _, drop := range drops {
		v.drop(drop.id, "b", drop.following...)
	}
}

func landed(
	t *testing.T,
	drops []dropped,
	order []string,
) []string {
	t.Helper()
	v := newVillage(t, neighbours(), "one", "two", "three")
	v.dropAll(drops)
	v.rest(order...)
	return v.level("b")
}

func (v *village) rest(
	ids ...string,
) {
	v.t.Helper()
	for _, id := range ids {
		v.works[id] = false
		if _, waits := v.books[id].Pending(); waits {
			require.NoError(v.t, v.ApplyMove(v.t.Context(), id, "", ""))
		}
	}
}

func (v *village) level(
	parent string,
) (
	ids []string,
) {
	for _, item := range v.repo.tree.Drawn(parent) {
		ids = append(ids, item.ID)
	}
	return ids
}

func neighbours() map[thread.ID]domainfolder.Placement {
	return map[thread.ID]domainfolder.Placement{
		"one": {Folder: "a", Order: 0}, "two": {Folder: "a", Order: 1}, "three": {Folder: "a", Order: 2},
		"x": {Folder: "b", Order: 0}, "y": {Folder: "b", Order: 1},
	}
}

type dropCase struct {
	name  string
	drops []dropped
	want  []string
}

func (c dropCase) run(
	t *testing.T,
) {
	t.Helper()
	for _, order := range [][]string{{"one", "two", "three"}, {"three", "two", "one"}, {"two", "one", "three"}} {
		assert.Equal(t, c.want, landed(t, c.drops, order), "they rest in the order %v", order)
	}
}

func TestRegression_ThreadsThatWaitForOnePlaceLandInTheOrderTheyWereDropped(t *testing.T) {
	tests := []dropCase{
		{"below each other", []dropped{{"one", []string{"y"}}, {"two", []string{"y"}}}, []string{"x", "one", "two", "y"}},
		{"above each other", []dropped{{"one", []string{"y"}}, {"two", []string{"one", "y"}}}, []string{"x", "two", "one", "y"}},
		{"with a row between", []dropped{{"one", []string{"y"}}, {"two", nil}}, []string{"x", "one", "y", "two"}},
		{"at the end", []dropped{{"one", nil}, {"two", nil}}, []string{"x", "y", "one", "two"}},
		{"between two that wait", []dropped{{"one", nil}, {"two", nil}, {"three", []string{"two"}}}, []string{"x", "y", "one", "three", "two"}},
		{"taken up again", []dropped{{"one", nil}, {"two", nil}, {"one", []string{"x", "y", "two"}}}, []string{"one", "x", "y", "two"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestRegression_AThreadThatWaitsKeepsItsPlaceWhenRowsComeAndGo(t *testing.T) {
	v := newVillage(t, neighbours(), "one")
	v.drop("one", "b", "y")

	v.drop("two", "b", "y")
	v.drop("three", "b", "one", "two", "y")
	v.drop("y", "a")
	v.rest("one")

	assert.Equal(t, []string{"x", "three", "one", "two"}, v.level("b"))
}

func TestMoveThread_WithoutWhatFollowsTheIndexSaysIt(t *testing.T) {
	v := newVillage(t, neighbours(), "one")

	require.NoError(t, v.mover().MoveThread(t.Context(), request.MoveThread{
		Space: spaceID, ID: "one", Parent: "b", Index: 1, RequestID: "r1",
	}))
	v.drop("x", "a")
	v.rest("one")

	assert.Equal(t, []string{"one", "y"}, v.level("b"))
}
