package relocation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestCancelMove_CallsOffWhatWasToFollow(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		waiting map[string]string
	}{
		{"its sub-thread follows it", "t1", map[string]string{"own": "other"}},
		{"only the sub-thread", "near", map[string]string{"t1": "r1", "own": "other"}},
		{"a thread that does not wait", "other", map[string]string{"t1": "r1", "near": "r1-near", "own": "other"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := familyWorld("/r")

			require.NoError(t, w.mover().CancelMove(t.Context(), tc.thread, "changed my mind"))

			assert.Equal(t, tc.waiting, w.threads.waiting)
		})
	}
}

func TestCancelMove_ReportsWhatFailed(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*moveWorld)
	}{
		{"thread record", func(w *moveWorld) { w.threads.err = errBoom }},
		{"tree", func(w *moveWorld) { w.repo.err = errBoom }},
		{"a move under way", func(w *moveWorld) { w.threads.moving = errBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := familyWorld("/r")
			tc.breakIt(w)

			require.ErrorIs(t, w.mover().CancelMove(t.Context(), "t1", ""), errBoom)
			assert.Contains(t, w.threads.waiting, "near")
		})
	}
}

func household() map[thread.ID]domainfolder.Placement {
	return map[thread.ID]domainfolder.Placement{
		"parent":     {Folder: "a", Order: 0},
		"child":      {Folder: "a", ParentThread: "parent", Order: 0},
		"sibling":    {Folder: "a", ParentThread: "parent", Order: 1},
		"grandchild": {Folder: "a", ParentThread: "child", Order: 0},
		"stranger":   {Folder: "a", Order: 1},
	}
}

func (v *village) cancel(
	id string,
) {
	v.t.Helper()
	require.NoError(v.t, v.mover().CancelMove(v.t.Context(), id, "changed my mind"))
}

func (v *village) remove(
	folder string,
	waits string,
) {
	v.t.Helper()
	removed, err := v.repo.tree.RemoveFolder(folder, v.working)
	require.NoError(v.t, err)
	v.repo.tree = removed
	v.fail(waits)
	gone := ledgermove.Move{RequestID: "to-" + folder + "-" + waits, To: folder}
	require.NoError(v.t, v.mover().CallBack(v.t.Context(), waits, gone))
}

func (v *village) stands() (
	all map[string]string,
) {
	all = map[string]string{}
	for id, at := range v.repo.tree.Placements() {
		all[id.String()] = at.Folder + "/" + at.ParentThread.String()
	}
	return all
}

func (v *village) everyoneRests() {
	v.t.Helper()
	v.rest("parent", "child", "sibling", "grandchild", "stranger")
}

type familyCase struct {
	name    string
	working []string
	happens func(v *village)
	want    map[string]string
}

func (c familyCase) run(
	t *testing.T,
) {
	t.Helper()
	v := newVillage(t, household(), c.working...)
	c.happens(v)
	v.everyoneRests()
	want := map[string]string{
		"parent": "a/", "child": "a/parent", "sibling": "a/parent", "grandchild": "a/child", "stranger": "a/",
	}
	for id, place := range c.want {
		want[id] = place
	}
	assert.Equal(t, want, v.stands())
	for id, record := range v.records {
		at, _ := v.repo.tree.Placement(thread.ID(id))
		assert.Equal(t, "/"+at.Folder, record.Cwd, "%s works where it stands", id)
	}
}

func allIn(
	folder string,
) map[string]string {
	return map[string]string{
		"parent": folder + "/", "child": folder + "/parent", "sibling": folder + "/parent", "grandchild": folder + "/child",
	}
}

func without(
	all map[string]string,
	id string,
	place string,
) map[string]string {
	all[id] = place
	return all
}

func TestRegression_AFamilyEndsTogetherWhoeverWorksWhenItMoves(t *testing.T) {
	everyone := []string{"parent", "child", "sibling", "grandchild"}
	moves := func(v *village) { v.drop("parent", "b") }
	tests := []familyCase{
		{"nobody works", nil, moves, allIn("b")},
		{"the parent works", []string{"parent"}, moves, allIn("b")},
		{"a child works", []string{"child"}, moves, allIn("b")},
		{"all work", everyone, moves, allIn("b")},
		{"the parent goes on to another place while it waits", []string{"parent"}, func(v *village) {
			v.drop("parent", "b")
			v.drop("parent", "c")
		}, allIn("c")},
		{"the parent goes on while a child still waits", []string{"child"}, func(v *village) {
			v.drop("parent", "b")
			v.drop("parent", "c")
		}, allIn("c")},
		{"the children are sorted while the parent waits", everyone, func(v *village) {
			v.drop("parent", "b")
			v.drop("sibling", "parent", "child")
		}, allIn("b")},
		{"another thread joins a parent that waits", []string{"parent"}, func(v *village) {
			v.drop("parent", "b")
			v.drop("stranger", "parent")
		}, without(allIn("b"), "stranger", "b/parent")},
		{"a child moved elsewhere goes its own way", everyone, func(v *village) {
			v.drop("parent", "b")
			v.drop("sibling", "c")
		}, without(allIn("b"), "sibling", "c/")},
		{"a child on its way elsewhere is not taken along", []string{"sibling"}, func(v *village) {
			v.drop("sibling", "c")
			v.drop("parent", "b")
		}, without(allIn("b"), "sibling", "c/")},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestRegression_AFamilyStaysTogetherWhenTheMoveComesToNothing(t *testing.T) {
	tests := []familyCase{
		{"called off, the children went ahead", []string{"parent"}, func(v *village) {
			v.drop("parent", "b")
			v.cancel("parent")
		}, nil},
		{"called off after it went on to another place", []string{"parent"}, func(v *village) {
			v.drop("parent", "b")
			v.drop("parent", "c")
			v.cancel("parent")
		}, nil},
		{"called off while all work", []string{"parent", "child", "sibling", "grandchild"}, func(v *village) {
			v.drop("parent", "b")
			v.cancel("parent")
		}, nil},
		{"called off while a child works where it went", []string{"parent"}, func(v *village) {
			v.drop("parent", "b")
			v.works["child"] = true
			v.cancel("parent")
		}, nil},
		{"put back where it works", []string{"parent"}, func(v *village) {
			v.drop("parent", "b")
			v.drop("parent", "a", "stranger")
		}, nil},
		{"a child moved elsewhere meanwhile stays there", []string{"parent"}, func(v *village) {
			v.drop("parent", "b")
			v.drop("sibling", "c")
			v.cancel("parent")
		}, map[string]string{"sibling": "c/"}},
		{"only the child's move is called off", []string{"child"}, func(v *village) {
			v.drop("parent", "b")
			v.cancel("child")
		}, without(allIn("b"), "child", "a/parent")},
		{"the place is deleted", []string{"parent"}, func(v *village) {
			v.drop("parent", "b")
			v.remove("b", "parent")
		}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestCallBack_ReportsWhatFailed(t *testing.T) {
	tests := map[string]func(*moveWorld){
		"thread record": func(w *moveWorld) { w.threads.err = errBoom },
		"tree":          func(w *moveWorld) { w.repo.err = errBoom },
	}
	for name, breakIt := range tests {
		t.Run(name, func(t *testing.T) {
			w := familyWorld("/r")
			breakIt(w)

			require.ErrorIs(t, w.mover().CallBack(context.Background(), "t1", ledgermove.Move{}), errBoom)
		})
	}
}
