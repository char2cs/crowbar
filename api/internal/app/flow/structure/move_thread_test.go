package structure_test

import (
	"context"
	"testing"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func threadWorld(
	cwd string,
) *moveWorld {
	w := newMoveWorld(
		[]domainfolder.Folder{
			atPath(ownedBy("repo", "", gitOwner, "repo:/r"), "/r"),
			ownedBy("wt", "repo", gitOwner, "wt:/w"),
			atPath(ownedBy("elsewhere", "", gitOwner, "e:/e"), "/e"),
			user("u", ""),
			user("failed-parent", ""),
		},
		map[thread.ID]domainfolder.Placement{
			"t1":    {Folder: "repo"},
			"child": {Folder: "repo", ParentThread: "t1"},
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
			ledgermove.Move{RequestID: "r1", To: "elsewhere", By: origin.OriginKindUser},
			nil,
		},
		{
			"applies at once when the thread is quiet",
			"elsewhere",
			true,
			ledgermove.Move{RequestID: "r1", To: "elsewhere", By: origin.OriginKindUser},
			[]string{"r1"},
		},
		{
			"drop on a thread row hangs the thread under it",
			"other",
			false,
			ledgermove.Move{RequestID: "r1", To: "u", ParentID: "other", By: origin.OriginKindUser},
			nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := threadWorld("/r")
			w.threads.ready = tc.ready

			err := w.mover().MoveThread(context.Background(), structure.MoveThreadRequest{Space: spaceID, ID: "t1", Parent: tc.parent, Index: 2, RequestID: "r1"})

			require.NoError(t, err)
			require.Len(t, w.threads.moves, 1)
			got := w.threads.moves[0]
			require.NotNil(t, got.Order)
			assert.Equal(t, 2, *got.Order)
			got.Order = nil
			assert.Equal(t, tc.wantMove, got)
			assert.Equal(t, tc.wantApplied, w.threads.applied)
		})
	}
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

			err := w.mover().MoveThread(context.Background(), structure.MoveThreadRequest{Space: spaceID, ID: "t1", Parent: tc.parent})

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

			err := w.mover().MoveThread(context.Background(), structure.MoveThreadRequest{Space: spaceID, ID: "t1", Parent: ""})

			require.ErrorIs(t, err, errBoom)
		})
	}
}

func TestMoveThread_UnplacedThreadIsNotFound(t *testing.T) {
	w := threadWorld("/r")

	err := w.mover().MoveThread(context.Background(), structure.MoveThreadRequest{Space: spaceID, ID: "ghost", Parent: ""})

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
