package space_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/space"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type fakeSpaceTree struct {
	snapshot folder.Snapshot
	err      error
	asked    []string
}

func (f *fakeSpaceTree) Tree(
	_ context.Context,
	space string,
) (
	snapshot folder.Snapshot,
	err error,
) {
	f.asked = append(f.asked, space)
	return f.snapshot, f.err
}

func spaceTree() folder.Snapshot {
	return folder.Snapshot{
		Offsets: structure.ReadOffsets{Folders: 5, Threads: 8},
		Tree: model.TreeView{
			Space: "s1",
			Folders: []model.FolderView{
				{ID: "f1", Space: "s1", Owner: "user"},
				{ID: "f2", Space: "s1", Owner: "ext", Parent: "f1"},
			},
			Threads: []model.TreeThreadView{{Thread: "t1", Folder: "f1"}},
		},
	}
}

type recordingPusher struct {
	mu     sync.Mutex
	limit  int
	frames []event.Frame
	live   []event.Frame
}

func (p *recordingPusher) Push(
	f event.Frame,
) (
	accepted bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.limit > 0 && len(p.frames)+len(p.live) >= p.limit {
		return false
	}
	p.frames = append(p.frames, f)
	return true
}

func (p *recordingPusher) PushLive(
	f event.Frame,
) (
	accepted bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.limit > 0 && len(p.frames)+len(p.live) >= p.limit {
		return false
	}
	p.live = append(p.live, f)
	return true
}

func (p *recordingPusher) ids() (ids []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, f := range append(append([]event.Frame{}, p.frames...), p.live...) {
		ids = append(ids, f.T+":"+f.ID)
	}
	return ids
}

func entity(
	id string,
) event.Frame {
	return event.Frame{T: event.FrameEntity, Kind: "folder", ID: id}
}

func wantedIDs(
	frames []event.Frame,
) (
	ids []string,
) {
	for _, f := range frames {
		ids = append(ids, f.T+":"+f.ID)
	}
	return ids
}

func TestSourceSpace_ReadSnapshotsTheTreeWithItsCursor(t *testing.T) {
	tree := &fakeSpaceTree{snapshot: spaceTree()}

	snap, err := space.NewSourceSpace(tree, &fakeThreadInfos{}).Read(t.Context(), "s1")

	require.NoError(t, err)
	assert.Equal(t, []string{"s1"}, tree.asked)
	assert.Equal(t, read.ReadCursor{"folder": 5, "agents": 8}, snap.Cursor)
	assert.Equal(t, []string{"entity:f1", "entity:f2", "entity:t1"}, wantedIDs(snap.Frames))
	assert.Equal(t, []string{"folder", "folder", "thread"}, wantedKinds(snap.Frames))
	assert.JSONEq(t, `{"thread":"t1","spaceId":"","folderId":"f1","order":0,"title":"","state":""}`, string(snap.Frames[2].Data))
}

func TestSourceSpace_ReadFailure(t *testing.T) {
	boom := errors.New("boom")

	_, err := space.NewSourceSpace(&fakeSpaceTree{err: boom}, &fakeThreadInfos{}).Read(t.Context(), "s1")

	require.ErrorIs(t, err, boom)
}

func TestSourceSpace_FramesCarryNoGitVocabulary(t *testing.T) {
	snap, err := space.NewSourceSpace(&fakeSpaceTree{snapshot: spaceTree()}, &fakeThreadInfos{}).Read(t.Context(), "s1")
	require.NoError(t, err)

	for _, frame := range snap.Frames {
		var fields map[string]any
		require.NoError(t, json.Unmarshal(frame.Data, &fields))
		for _, banned := range []string{"git", "forge", "workspace", "repo", "repoId", "branch", "worktree", "reviewThread"} {
			assert.NotContains(t, fields, banned)
		}
		assert.NotContains(t, []string{"git_status", "review_thread", "repo", "workspace"}, frame.Kind)
	}
}

func TestSourceSpace_DeltasFollowTheSnapshotThroughTheJoin(t *testing.T) {
	src := space.NewSourceSpace(&fakeSpaceTree{snapshot: spaceTree()}, &fakeThreadInfos{})
	out := &recordingPusher{}
	join := join.NewReadJoin(scope.Scope{Kind: scope.ScopeSpace, Key: "s1"}, out)
	snap, err := src.Read(t.Context(), "s1")
	require.NoError(t, err)
	require.True(t, join.Complete(snap))

	covered, err := src.FolderUpserted(5, model.FolderView{ID: "f1"})
	require.NoError(t, err)
	changed, err := src.FolderUpserted(6, model.FolderView{ID: "f1", Owner: "user", Order: 2})
	require.NoError(t, err)
	placed, err := src.ThreadPlaced(t.Context(), 9, model.TreeThreadView{Thread: "t2", Folder: "f2"})
	require.NoError(t, err)
	coveredThread, err := src.ThreadPlaced(t.Context(), 8, model.TreeThreadView{Thread: "t1"})
	require.NoError(t, err)
	decorated := src.Signalled(event.Fact{Name: event.DecorationsChanged, Target: "s1", Payload: json.RawMessage(`{"revision":3}`)})
	for _, d := range []read.ReadDelta{covered, changed, placed, coveredThread, src.FolderRemoved(7, "f2"), src.ThreadRemoved(10, "t2"), decorated} {
		require.True(t, join.Offer(d))
	}

	assert.Equal(t, []string{"entity:f1", "entity:f2", "entity:t1", "synced:"}, wantedIDs(out.frames))
	assert.Equal(t, []string{"entity:f1", "entity:t2", "entity:f2", "entity:t2", "signal:s1"}, wantedIDs(out.live))
	assert.True(t, out.live[2].Gone)
	assert.True(t, out.live[3].Gone)
	assert.Equal(t, "space:s1", out.live[0].Scope)
	assert.Equal(t, event.Frame{
		T:     event.FrameSignal,
		Scope: "space:s1",
		Kind:  "decorations.changed",
		ID:    "s1",
		Data:  json.RawMessage(`{"revision":3}`),
	}, out.live[4])
}

func TestSourceSpace_SignalledNamesTheFact(t *testing.T) {
	src := space.NewSourceSpace(&fakeSpaceTree{}, &fakeThreadInfos{})
	tests := []event.Name{event.DecorationsChanged, event.SlotChanged, event.ExtensionChanged}
	for _, name := range tests {
		t.Run(string(name), func(t *testing.T) {
			delta := src.Signalled(event.Fact{Name: name, Target: "x"})

			assert.Equal(t, event.FrameSignal, delta.Frame.T)
			assert.Equal(t, string(name), delta.Frame.Kind)
			assert.Zero(t, delta.Seq)
		})
	}
}

func wantedKinds(
	frames []event.Frame,
) (
	kinds []string,
) {
	for _, f := range frames {
		kinds = append(kinds, f.Kind)
	}
	return kinds
}
