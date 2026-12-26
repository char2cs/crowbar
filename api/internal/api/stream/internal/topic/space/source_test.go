package space_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/space"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceview"
	folderread "github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type fakeSpaceTree struct {
	snapshot folderread.Snapshot
	err      error
	asked    []string
}

func (f *fakeSpaceTree) Tree(
	_ context.Context,
	spaceID string,
) (
	snapshot folderread.Snapshot,
	err error,
) {
	f.asked = append(f.asked, spaceID)
	return f.snapshot, f.err
}

func (f *fakeSpaceTree) ShownFolder(
	_ context.Context,
	_ string,
	id string,
) (
	folderview.View,
	bool,
	error,
) {
	for _, view := range f.snapshot.Tree.Folders {
		if view.ID == id {
			return view, true, f.err
		}
	}
	return folderview.View{}, false, f.err
}

func (f *fakeSpaceTree) ShownThread(
	_ context.Context,
	_ string,
	id string,
) (
	folderview.ThreadView,
	bool,
	error,
) {
	for _, view := range f.snapshot.Tree.Threads {
		if view.Thread == id {
			return view, true, f.err
		}
	}
	return folderview.ThreadView{}, false, f.err
}

func spaceTree() folderread.Snapshot {
	return folderread.Snapshot{
		Offsets: structure.ReadOffsets{Folders: 5, Threads: 8},
		Tree: spaceview.Tree{
			Space: "s1",
			Folders: []folderview.View{
				{ID: "f1", Space: "s1", Owner: "user"},
				{ID: "f2", Space: "s1", Owner: "ext", Parent: "f1"},
			},
			Threads: []folderview.ThreadView{{Thread: "t1", Folder: "f1"}},
		},
	}
}

type recordingPusher struct {
	mu     sync.Mutex
	limit  int
	frames []wire.Frame
	live   []wire.Frame
}

func (p *recordingPusher) Push(
	f wire.Frame,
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
	f wire.Frame,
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

func wantedIDs(
	frames []wire.Frame,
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

	snap, err := space.NewSource(tree, &fakeThreadInfos{}).Read(t.Context(), "s1")

	require.NoError(t, err)
	assert.Equal(t, []string{"s1"}, tree.asked)
	assert.Equal(t, topic.Cursor{"folder": 5, "agents": 8}, snap.Cursor)
	assert.Equal(t, []string{"entity:f1", "entity:f2", "entity:t1"}, wantedIDs(snap.Frames))
	assert.Equal(t, []string{"folder", "folder", "thread"}, wantedKinds(snap.Frames))
	assert.JSONEq(t, `{"thread":"t1","spaceId":"","folderId":"f1","order":0,"title":"","state":"","createdAt":"0001-01-01T00:00:00Z"}`, string(snap.Frames[2].Data))
}

func TestSourceSpace_ReadFailure(t *testing.T) {
	boom := errors.New("boom")

	_, err := space.NewSource(&fakeSpaceTree{err: boom}, &fakeThreadInfos{}).Read(t.Context(), "s1")

	require.ErrorIs(t, err, boom)
}

func TestSourceSpace_FramesCarryNoGitVocabulary(t *testing.T) {
	snap, err := space.NewSource(&fakeSpaceTree{snapshot: spaceTree()}, &fakeThreadInfos{}).Read(t.Context(), "s1")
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
	src := space.NewSource(&fakeSpaceTree{snapshot: spaceTree()}, &fakeThreadInfos{})
	out := &recordingPusher{}
	joined := join.NewJoin(subscription.Scope{Kind: subscription.Space, Key: "s1"}, out)
	snap, err := src.Read(t.Context(), "s1")
	require.NoError(t, err)
	require.True(t, joined.Complete(snap))

	covered, err := src.FolderUpserted(5, folderview.View{ID: "f1"})
	require.NoError(t, err)
	changed, err := src.FolderUpserted(6, folderview.View{ID: "f1", Owner: "user", Order: 2})
	require.NoError(t, err)
	placed, err := src.ThreadPlaced(t.Context(), agentsFact(9, "t2"), folderview.ThreadView{Thread: "t2", Folder: "f2"})
	require.NoError(t, err)
	coveredThread, err := src.ThreadPlaced(t.Context(), agentsFact(8, "t1"), folderview.ThreadView{Thread: "t1"})
	require.NoError(t, err)
	decorated := src.Signalled(event.Fact{Name: event.DecorationsChanged, Target: "s1", Payload: json.RawMessage(`{"revision":3}`)})
	for _, d := range []topic.Delta{covered, changed, placed, coveredThread, src.FolderRemoved(7, "f2"), src.ThreadRemoved(agentsFact(10, "t2")), decorated} {
		require.True(t, joined.Offer(d))
	}

	assert.Equal(t, []string{"entity:f1", "entity:f2", "entity:t1", "synced:"}, wantedIDs(out.frames))
	assert.Equal(t, []string{"entity:f1", "entity:t2", "entity:f2", "entity:t2", "signal:s1"}, wantedIDs(out.live))
	assert.True(t, out.live[2].Gone)
	assert.True(t, out.live[3].Gone)
	assert.Equal(t, "space:s1", out.live[0].Scope)
	assert.Equal(t, wire.Frame{
		T:     wire.FrameSignal,
		Scope: "space:s1",
		Kind:  "decorations.changed",
		ID:    "s1",
		Data:  json.RawMessage(`{"revision":3}`),
	}, out.live[4])
}

func TestSourceSpace_FolderThreadFactsPassTheAgentsCursor(t *testing.T) {
	tree := &fakeSpaceTree{snapshot: spaceTree()}
	tree.snapshot.Offsets = structure.ReadOffsets{Folders: 5, Threads: 100}
	src := space.NewSource(tree, &fakeThreadInfos{})
	deltas := space.NewDeltas(src, tree)
	tests := []struct {
		name string
		fact event.Fact
		gone bool
	}{
		{name: "a moved thread", fact: event.Fact{Name: event.ThreadMoved, Target: "t1", Source: "folder", Seq: 6}},
		{name: "a placed thread", fact: event.Fact{Name: event.ThreadPlaced, Target: "t1", Source: "folder", Seq: 6}},
		{name: "a placed thread that left", fact: event.Fact{Name: event.ThreadPlaced, Target: "t9", Source: "folder", Seq: 6}, gone: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := joinedThrough(t, src, deltas, tt.fact)

			require.Equal(t, []string{"entity:" + tt.fact.Target}, wantedIDs(out.live))
			assert.Equal(t, tt.gone, out.live[0].Gone)
		})
	}
}

func TestSourceSpace_SignalledNamesTheFact(t *testing.T) {
	src := space.NewSource(&fakeSpaceTree{}, &fakeThreadInfos{})
	tests := []event.Name{event.DecorationsChanged, event.SlotChanged, event.ExtensionChanged}
	for _, name := range tests {
		t.Run(string(name), func(t *testing.T) {
			delta := src.Signalled(event.Fact{Name: name, Target: "x"})

			assert.Equal(t, wire.FrameSignal, delta.Frame.T)
			assert.Equal(t, string(name), delta.Frame.Kind)
			assert.Zero(t, delta.Seq)
		})
	}
}

func wantedKinds(
	frames []wire.Frame,
) (
	kinds []string,
) {
	for _, f := range frames {
		kinds = append(kinds, f.Kind)
	}
	return kinds
}

func agentsFact(
	seq int64,
	id string,
) event.Fact {
	return event.Fact{Source: "agents", Seq: seq, Target: id}
}

func joinedThrough(
	t *testing.T,
	src *space.Source,
	deltas join.Deltas,
	fact event.Fact,
) (
	out *recordingPusher,
) {
	t.Helper()
	scope := subscription.Scope{Kind: subscription.Space, Key: "s1"}
	out = &recordingPusher{}
	joined := join.NewJoin(scope, out)
	snap, err := src.Read(t.Context(), scope.Key)
	require.NoError(t, err)
	require.True(t, joined.Complete(snap))
	held, err := deltas.Deltas(t.Context(), scope, fact)
	require.NoError(t, err)
	for _, d := range held {
		require.True(t, joined.Offer(d))
	}
	return out
}
