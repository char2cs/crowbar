package relocation_test

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func threadWorld(
	cwd string,
) *moveWorld {
	w := newMoveWorld(
		[]domainfolder.Folder{
			atPath(ownedBy("repo", "", gitOwner, "repo:/r"), "/r"),
			user("wt", "repo"),
			ownedBy("branch", "repo", gitOwner, "wt:/w"),
			atPath(ownedBy("elsewhere", "", gitOwner, "e:/e"), "/e"),
			user("u", ""),
			user("failed-parent", ""),
		},
		map[thread.ID]domainfolder.Placement{
			"t1":    {Folder: "repo"},
			"child": {Folder: "wt", ParentThread: "t1"},
			"other": {Folder: "u"},
		},
	)
	w.threads.records["t1"] = agent.Thread{ID: "t1", SpaceID: spaceID, Cwd: cwd}
	return w
}

func TestMoveThread_RequestedMoveCarriesTheDrop(t *testing.T) {
	tests := []struct {
		name        string
		parent      string
		ready       bool
		wantMove    ledgermove.Move
		wantApplied []string
	}{
		{
			"waits for the running turn",
			"elsewhere",
			false,
			ledgermove.Move{RequestID: "r1", To: "elsewhere", By: event.OriginKindUser},
			nil,
		},
		{
			"applies at once when the thread is quiet",
			"elsewhere",
			true,
			ledgermove.Move{RequestID: "r1", To: "elsewhere", By: event.OriginKindUser},
			[]string{"r1"},
		},
		{
			"drop on a thread row hangs the thread under it",
			"other",
			false,
			ledgermove.Move{RequestID: "r1", To: "u", ParentID: "other", By: event.OriginKindUser},
			nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := threadWorld("/r")
			w.threads.ready = tc.ready

			err := w.mover().MoveThread(context.Background(), request.MoveThread{Space: spaceID, ID: "t1", Parent: tc.parent, Index: 2, RequestID: "r1", Following: []string{"below"}})

			require.NoError(t, err)
			require.Len(t, w.threads.moves, 1)
			got := w.threads.moves[0]
			require.NotNil(t, got.Order)
			assert.Equal(t, 2, *got.Order)
			assert.Equal(t, []string{"below"}, got.Following)
			assert.Equal(t, tc.wantMove, unordered([]ledgermove.Move{got})[0])
			assert.Equal(t, tc.wantApplied, w.threads.applied)
		})
	}
}

func TestMoveThread_ARowPutBackWhereItWorksCallsItsWaitingMoveOff(t *testing.T) {
	family := map[string]string{"t1": "r1", "near": "r1-near", "own": "other"}
	tests := []struct {
		name    string
		cwd     string
		waiting map[string]string
		stays   map[string]string
		order   int
	}{
		{"it works there", "/r", family, map[string]string{"own": "other"}, 1},
		{"it is to work there", "/e", family, map[string]string{"own": "other"}, 0},
		{"only its sub-thread waits", "/r", map[string]string{"own": "other"}, map[string]string{"own": "other"}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := familyWorld(tc.cwd)
			w.threads.waiting = maps.Clone(tc.waiting)
			w.working["t1"] = tc.waiting["t1"] != ""

			err := w.mover().MoveThread(t.Context(), request.MoveThread{Space: spaceID, ID: "t1", Parent: "repo", Index: 1, RequestID: "r2"})

			require.NoError(t, err)
			assert.Equal(t, tc.stays, w.threads.waiting)
			at, _ := w.repo.tree.Placement("t1")
			assert.Equal(t, tc.order, at.Order)
		})
	}
}

func TestMoveThread_ARowWhoseMoveIsUnderWayIsNotPutBack(t *testing.T) {
	w := familyWorld("/r")
	w.threads.moving = errBoom

	err := w.mover().MoveThread(t.Context(), request.MoveThread{Space: spaceID, ID: "t1", Parent: "repo", Index: 1, RequestID: "r2"})

	require.ErrorIs(t, err, errBoom)
	assert.Empty(t, w.repo.trace)
}

func TestMoveThread_ARowWhoseMoveEndedMeanwhileMovesBack(t *testing.T) {
	w := familyWorld("/r")
	w.threads.lands = "/e"

	err := w.mover().MoveThread(t.Context(), request.MoveThread{Space: spaceID, ID: "t1", Parent: "repo", Index: 1, RequestID: "r2"})

	require.NoError(t, err)
	assert.Empty(t, w.repo.trace)
	require.NotEmpty(t, w.threads.moves)
	assert.Equal(t, "repo", w.threads.moves[0].To)
}

func familyWorld(
	cwd string,
) *moveWorld {
	w := threadWorld(cwd)
	placements := w.repo.tree.Placements()
	placements["near"] = domainfolder.Placement{Folder: "repo", ParentThread: "t1"}
	placements["own"] = domainfolder.Placement{Folder: "repo", ParentThread: "t1"}
	w.repo.tree = tree.Load(spaceID, w.repo.tree.Folders(), placements)
	w.threads.waiting = map[string]string{"t1": "r1", "near": "r1-near", "own": "other"}
	w.threads.with = map[string]string{"near": "t1"}
	return w
}

func TestMoveThread_RefusedRowsReturnWithTheirReason(t *testing.T) {
	tests := []struct {
		name     string
		cwd      string
		parent   string
		prepare  func(*moveWorld)
		wantCode problem.Code
	}{
		{"cycle inside the cwd subtree", "/r", "child", nil, problem.TreeCycle},
		{"cycle outside the cwd subtree", "/e", "child", nil, problem.TreeCycle},
		{
			"a failed target",
			"/r",
			"elsewhere",
			func(w *moveWorld) {
				w.repo.tree = tree.Load(spaceID, failedTarget(w), w.repo.tree.Placements())
			},
			problem.TreeCrossContext,
		},
		{"owner off", "/r", "wt", func(w *moveWorld) { w.extensions.on = ownersOn() }, problem.Unavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := prepared(threadWorld(tc.cwd), tc.prepare)

			err := w.mover().MoveThread(context.Background(), request.MoveThread{Space: spaceID, ID: "t1", Parent: tc.parent})

			require.Error(t, err)
			assert.Equal(t, tc.wantCode, problem.CodeOf(err))
			assert.Empty(t, w.repo.trace)
			assert.Empty(t, w.threads.moves)
		})
	}
}

func failedTarget(
	w *moveWorld,
) (
	folders []domainfolder.Folder,
) {
	for _, stored := range w.repo.tree.Folders() {
		if stored.ID == "elsewhere" {
			stored.State = domainfolder.Failed("setup failed")
		}
		folders = append(folders, stored)
	}
	return folders
}

func refusesAThread(
	t *testing.T,
	cwd string,
	parent string,
) {
	t.Helper()
	w := threadWorld(cwd)
	w.repo.tree = tree.Load(spaceID, append(w.repo.tree.Folders(), user("under", "branch")), w.repo.tree.Placements())

	err := w.mover().MoveThread(t.Context(), request.MoveThread{Space: spaceID, ID: "t1", Parent: parent, RequestID: "r1"})

	require.Error(t, err)
	assert.Equal(t, problem.Conflict, problem.CodeOf(err))
	assert.Equal(t, "That branch hasn't been checked out yet — try again once it has", problem.Of(err).Message)
	assert.Empty(t, w.repo.trace)
	assert.Empty(t, w.threads.moves)
}

func TestMoveThread_ABranchThatIsNotCheckedOutTakesNoThread(
	t *testing.T,
) {
	tests := [][2]string{{"/r", "branch"}, {"/r", "under"}, {"/e", "branch"}, {"/e", "under"}}
	for _, tc := range tests {
		t.Run(tc[0]+" "+tc[1], func(t *testing.T) {
			refusesAThread(t, tc[0], tc[1])
		})
	}
}

func movesWithinAnUncheckedBranch(
	t *testing.T,
	from string,
	to string,
) {
	t.Helper()
	w := threadWorld("/r")
	placements := w.repo.tree.Placements()
	placements["t1"] = domainfolder.Placement{Folder: from}
	w.repo.tree = tree.Load(spaceID, append(w.repo.tree.Folders(), user("under", "branch")), placements)

	err := w.mover().MoveThread(t.Context(), request.MoveThread{Space: spaceID, ID: "t1", Parent: to, RequestID: "r1"})

	require.NoError(t, err)
}

func TestMoveThread_AThreadMovesWithinItsOwnUncheckedBranch(
	t *testing.T,
) {
	for from, to := range map[string]string{"branch": "under", "under": "branch"} {
		t.Run(from+" to "+to, func(t *testing.T) {
			movesWithinAnUncheckedBranch(t, from, to)
		})
	}
}

func TestMoveThread_ARequestedMoveNeedsItsRequestID(t *testing.T) {
	w := threadWorld("/r")

	err := w.mover().MoveThread(context.Background(), request.MoveThread{Space: spaceID, ID: "t1", Parent: "elsewhere"})

	require.Error(t, err)
	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
	assert.Equal(t, "requestId is required", problem.Of(err).Message)
	assert.Empty(t, w.threads.moves)
}

func TestMoveThread_SourceErrorsSurface(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*moveWorld)
	}{
		{"tree", func(w *moveWorld) { w.repo.err = errBoom }},
		{"thread record", func(w *moveWorld) { w.threads.err = errBoom }},
		{"space", func(w *moveWorld) { w.spaces.err = errBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := threadWorld(spaceRoot)
			tc.breakIt(w)

			err := w.mover().MoveThread(context.Background(), request.MoveThread{Space: spaceID, ID: "t1", Parent: ""})

			require.ErrorIs(t, err, errBoom)
		})
	}
}

func TestMoveThread_UnplacedThreadIsNotFound(t *testing.T) {
	w := threadWorld("/r")

	err := w.mover().MoveThread(context.Background(), request.MoveThread{Space: spaceID, ID: "ghost", Parent: ""})

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestMoveThread_AWorkingThreadIsPlacedAtOnceUnlessItsDirectoryChanges(t *testing.T) {
	tests := []struct {
		name      string
		parent    string
		wantTrace []string
		wantMoves int
	}{
		{"on a folder of its own checkout", "wt", []string{"place:t1"}, 0},
		{"on a thread that works where it does", "peer", []string{"place:t1"}, 0},
		{"on a folder elsewhere it waits for the turn", "elsewhere", nil, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := threadWorld("/r")
			placements := w.repo.tree.Placements()
			placements["peer"] = domainfolder.Placement{Folder: "repo"}
			w.repo.tree = tree.Load(spaceID, w.repo.tree.Folders(), placements)
			w.working["t1"] = true

			err := w.mover().MoveThread(t.Context(), request.MoveThread{Space: spaceID, ID: "t1", Parent: tc.parent, RequestID: "r1"})

			require.NoError(t, err)
			assert.Equal(t, tc.wantTrace, w.repo.trace)
			assert.Len(t, w.threads.moves, tc.wantMoves)
		})
	}
}

func TestMoveThread_CwdSubtreeDecidesPlaceOrThreadMove(t *testing.T) {
	tests := []struct {
		name      string
		cwd       string
		parent    string
		wantTrace []string
		wantMoves int
	}{
		{"inside its cwd subtree", "/r", "wt", []string{"place:t1"}, 0},
		{"dropped on a thread that works at the Space root", "/r", "other", nil, 1},
		{"outside its cwd subtree", "/r", "elsewhere", nil, 1},
		{"Space level when the cwd is the Space root", spaceRoot, "", []string{"place:t1"}, 0},
		{"Space level when the cwd is a folder's path", "/r", "", nil, 1},
		{"a pending thread has no cwd yet", "", "wt", nil, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := threadWorld(tc.cwd)

			err := w.mover().MoveThread(context.Background(), request.MoveThread{Space: spaceID, ID: "t1", Parent: tc.parent, Index: 2, RequestID: "r1"})

			require.NoError(t, err)
			assert.Equal(t, tc.wantTrace, w.repo.trace)
			assert.Len(t, w.threads.moves, tc.wantMoves)
			assert.Empty(t, w.extensions.calls)
		})
	}
}

func TestMoveThread_ItsSubThreadsLeaveTheFolderWithIt(t *testing.T) {
	tests := []struct {
		name   string
		parent string
		want   []ledgermove.Move
	}{
		{"into another repo", "elsewhere", []ledgermove.Move{
			{RequestID: "r1", To: "elsewhere", By: event.OriginKindUser},
			{RequestID: "r1-sub", To: "elsewhere", ParentID: "t1", With: "t1", By: event.OriginKindUser},
			{RequestID: "r1-grandchild", To: "elsewhere", ParentID: "sub", With: "t1", By: event.OriginKindUser},
		}},
		{"reordered where it is", "repo", []ledgermove.Move{
			{RequestID: "r1", To: "repo", By: event.OriginKindUser},
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := threadWorld("/somewhere")
			nested, err := w.repo.tree.InsertThread("sub", domainfolder.Placement{Folder: "repo", ParentThread: "t1"}, 0)
			require.NoError(t, err)
			nested, err = nested.InsertThread("grandchild", domainfolder.Placement{Folder: "repo", ParentThread: "sub"}, 0)
			require.NoError(t, err)
			w.repo.tree = nested

			err = w.mover().MoveThread(context.Background(), request.MoveThread{Space: spaceID, ID: "t1", Parent: tc.parent, RequestID: "r1"})

			require.NoError(t, err)
			assert.Equal(t, tc.want, unordered(w.threads.moves))
		})
	}
}

func TestMoveThread_ItsSubThreadsKeepTheirPositions(t *testing.T) {
	w := threadWorld("/somewhere")
	placements := w.repo.tree.Placements()
	placements["second"] = domainfolder.Placement{Folder: "repo", ParentThread: "t1", Order: -3}
	placements["third"] = domainfolder.Placement{Folder: "repo", ParentThread: "t1", Order: 7}
	placements["first"] = domainfolder.Placement{Folder: "repo", ParentThread: "t1", Order: -5}
	w.repo.tree = tree.Load(spaceID, w.repo.tree.Folders(), placements)

	err := w.mover().MoveThread(t.Context(), request.MoveThread{Space: spaceID, ID: "t1", Parent: "elsewhere", RequestID: "r1"})

	require.NoError(t, err)
	positions := map[string]int{}
	for _, move := range w.threads.moves[1:] {
		positions[move.RequestID] = *move.Order
	}
	assert.Equal(t, map[string]int{"r1-first": 0, "r1-second": 1, "r1-third": domainfolder.LastPosition}, positions)
}

func unordered(
	moves []ledgermove.Move,
) []ledgermove.Move {
	got := slices.Clone(moves)
	for i := range got {
		got[i].Order, got[i].Following = nil, nil
	}
	return got
}
