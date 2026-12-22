package hub_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestHubSession_SubRefusesWhatAdmissionRefuses(t *testing.T) {
	tests := []struct {
		name  string
		scope string
	}{
		{"unknown kind", "nope:x"},
		{"keyed scope without a key", "space"},
		{"scope too long", "space:" + strings.Repeat("x", wire.MaxScopeLen)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newHubRig(t, nil)
			client := rig.connect(t)

			client.sub(t, tt.scope)
			frame := client.socket.frame(t)

			assert.Equal(t, wire.FrameClosed, frame.T)
			assert.Equal(t, wire.ReasonRefused, frame.Reason)
			assert.Equal(t, problem.InvalidArgument, frame.Problem.Code)
			assert.Empty(t, rig.emitter.names())
		})
	}
}

func TestHubSession_UnsubLeavesTheScopeAndStopsItsFacts(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.deltas.out = []topic.Delta{{Frame: entity("late")}}
	client := rig.connect(t)
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	client.unsub(t, "space:s1")
	client.sub(t, "space:s2")
	client.synced(t, "space:s2")
	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1"}))
	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s2"}))

	frame := client.socket.frame(t)
	assert.Equal(t, "space:s2", frame.Scope)
	assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceClosed, event.SpaceOpened}, rig.emitter.names())
}

func TestHubSession_UnsubOfAnUnknownScopeIsIgnored(t *testing.T) {
	rig := newHubRig(t, nil)
	client := rig.connect(t)

	client.unsub(t, "nope")
	client.unsub(t, "space:never")
	client.sub(t, "space:s1")

	client.synced(t, "space:s1")
	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
}

func TestHubSession_ASubscribedScopeIsSnapshottedAgain(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.reader.snap = topic.Snapshot{Frames: []wire.Frame{entity("a")}}
	client := rig.connect(t)

	client.sub(t, "space:s1")
	client.synced(t, "space:s1")
	client.sub(t, "space:s1")
	frames := []wire.Frame{client.socket.frame(t), client.socket.frame(t)}

	assert.Equal(t, []string{"entity:a", "synced:"}, wantedIDs(frames))
	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
}

func TestHubSession_AFactReachesOnlyTheClientsHoldingItsScope(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.deltas.out = []topic.Delta{{Frame: entity("changed")}}
	holder, other := rig.connect(t), rig.connect(t)
	holder.sub(t, "space:s1")
	holder.synced(t, "space:s1")
	other.sub(t, "space:s2")
	other.synced(t, "space:s2")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1", Target: "f1"}))
	frame := holder.socket.frame(t)
	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s2", Target: "f1"}))
	otherFrame := other.socket.frame(t)

	assert.Equal(t, "entity:changed", frame.T+":"+frame.ID)
	assert.Equal(t, "space:s1", frame.Scope)
	assert.Equal(t, "space:s2", otherFrame.Scope)
	assert.Equal(t, []subscription.Scope{
		{Kind: subscription.Space, Key: "s1"},
		{Kind: subscription.Space, Key: "s2"},
	}, rig.deltas.scopes)
}

func TestHubSession_ADeltaTheSnapshotCoversIsDropped(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.reader.snap = topic.Snapshot{Cursor: topic.Cursor{"folder": 5}}
	rig.deltas.out = []topic.Delta{
		{Source: "folder", Seq: 5, Frame: entity("covered")},
		{Source: "folder", Seq: 6, Frame: entity("fresh")},
	}
	client := rig.connect(t)
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1"}))
	frame := client.socket.frame(t)

	assert.Equal(t, "fresh", frame.ID)
}

func TestHubSession_AResyncFactClosesTheSpaceScopeForTheClient(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.deltas.out = []topic.Delta{{Frame: entity("after")}}
	client := rig.connect(t)
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.Resync, Space: "s1", Target: "s1"}))
	frame := client.socket.frame(t)
	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1"}))
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	assert.Equal(t, wire.FrameClosed, frame.T)
	assert.Equal(t, wire.ReasonResync, frame.Reason)
	assert.Equal(t, "space:s1", frame.Scope)
	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
}

func TestHubSession_AFactTheSourceCannotTurnIntoDeltasEndsTheConnection(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.deltas.err = problem.ErrUnavailable
	client := rig.connect(t)
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.FolderChanged, Space: "s1"}))

	assert.Equal(t, wire.CloseResync, <-client.socket.code)
	<-client.done
}

func TestHubSession_AFactOfAScopeWithoutDeltasOrAJoinIsIgnored(t *testing.T) {
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{wire.Synced("")}})
	client := rig.connect(t)
	client.sub(t, "chat:t1")
	client.synced(t, "chat:t1")

	require.NoError(t, rig.bus.fire(t.Context(), event.Fact{Name: event.ThreadChanged, Space: "s9", Target: "t1"}))
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	assert.Empty(t, rig.deltas.scopes)
}

type holdingSource struct {
	frames  []wire.Frame
	stopped chan string
}

func (s *holdingSource) Attach(
	ctx context.Context,
	key string,
	_ int64,
	emit func(f wire.Frame),
) error {
	for _, f := range s.frames {
		emit(f)
	}
	<-ctx.Done()
	if s.stopped != nil {
		s.stopped <- key
	}
	return nil
}

func TestHubSession_SubToAChatFollowsItAndCountsTheViewer(t *testing.T) {
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{row(), wire.Synced("")}})
	client := rig.connect(t)

	client.sub(t, "chat:t1")
	frames := []wire.Frame{client.socket.frame(t), client.socket.frame(t)}

	assert.Equal(t, []string{"row:", "synced:"}, wantedIDs(frames))
	assert.Equal(t, "chat:t1", frames[0].Scope)
	assert.Equal(t, []event.Name{event.ThreadOpened}, rig.emitter.names())
	assert.Equal(t, []string{"viewed:t1"}, rig.runs.calls)
}

func TestHubSession_UnsubStopsTheFollowAndUnviewsTheChat(t *testing.T) {
	stopped := make(chan string, 1)
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{wire.Synced("")}, stopped: stopped})
	client := rig.connect(t)
	client.sub(t, "chat:t1")
	client.synced(t, "chat:t1")

	client.unsub(t, "chat:t1")

	assert.Equal(t, "t1", <-stopped)
	client.leave(t)
	assert.Equal(t, []string{"viewed:t1", "unviewed:t1"}, rig.runs.calls)
}

func TestHubSession_DisconnectStopsEveryFollow(t *testing.T) {
	stopped := make(chan string, 2)
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{wire.Synced("")}, stopped: stopped})
	client := rig.connect(t)
	client.sub(t, "chat:t1")
	client.synced(t, "chat:t1")
	client.sub(t, "chat:t2")
	client.synced(t, "chat:t2")

	client.leave(t)

	assert.ElementsMatch(t, []string{"t1", "t2"}, []string{<-stopped, <-stopped})
	assert.ElementsMatch(t, []string{"viewed:t1", "viewed:t2", "unviewed:t1", "unviewed:t2"}, rig.runs.calls)
}

func TestHubSession_AFollowThatEndsReleasesTheChat(t *testing.T) {
	tests := []struct {
		name   string
		source *scriptedSource
		reason string
	}{
		{"source returns", &scriptedSource{}, wire.ReasonResync},
		{"source refuses", &scriptedSource{err: problem.ErrNotFound}, wire.ReasonRefused},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newHubRig(t, tt.source)
			client := rig.connect(t)

			client.sub(t, "chat:t1")
			frame := client.socket.frame(t)
			client.leave(t)

			assert.Equal(t, wire.FrameClosed, frame.T)
			assert.Equal(t, tt.reason, frame.Reason)
			assert.Equal(t, "chat:t1", frame.Scope)
			assert.Equal(t, []string{"viewed:t1", "unviewed:t1"}, rig.runs.calls)
		})
	}
}

func TestHubSession_AChatAlreadyFollowedIsNotFollowedTwice(t *testing.T) {
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{wire.Synced("")}})
	client := rig.connect(t)
	client.sub(t, "chat:t1")
	client.synced(t, "chat:t1")

	client.sub(t, "chat:t1")
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	require.Equal(t, []string{"viewed:t1"}, rig.runs.calls)
}

func TestHubSession_SubSendsTheSnapshotUnderTheScopeThenSyncs(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.reader.snap = topic.Snapshot{Frames: []wire.Frame{entity("a"), entity("b")}, Unread: []string{"t1"}}
	client := rig.connect(t)

	client.sub(t, "space:s1")
	frames := []wire.Frame{client.socket.frame(t), client.socket.frame(t), client.socket.frame(t)}

	assert.Equal(t, []string{"entity:a", "entity:b", "synced:"}, wantedIDs(frames))
	for _, f := range frames {
		assert.Equal(t, "space:s1", f.Scope)
	}
	assert.Equal(t, []string{"t1"}, frames[2].Unread)
}

func TestHubSession_ASnapshotThatCannotBeReadEndsTheScopeOrTheConnection(t *testing.T) {
	t.Run("scope gone", func(t *testing.T) {
		rig := newHubRig(t, nil)
		rig.reader.err = problem.ErrNotFound
		client := rig.connect(t)

		client.sub(t, "space:s1")
		frame := client.socket.frame(t)

		assert.Equal(t, wire.ReasonRefused, frame.Reason)
		assert.Equal(t, problem.NotFound, frame.Problem.Code)
		client.leave(t)
		assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceClosed}, rig.emitter.names())
	})
	t.Run("read failed", func(t *testing.T) {
		rig := newHubRig(t, nil)
		rig.reader.err = problem.ErrUnavailable
		client := rig.connect(t)

		client.sub(t, "space:s1")

		assert.Equal(t, wire.CloseResync, <-client.socket.code)
		<-client.done
	})
}

type slowFiles struct {
	mu      sync.Mutex
	refusal error
	live    int
	entered chan string
	gates   map[string]chan struct{}
	stopped chan string
}

func newSlowFiles(
	gated ...string,
) (
	f *slowFiles,
) {
	f = &slowFiles{
		entered: make(chan string, 16),
		gates:   map[string]chan struct{}{},
		stopped: make(chan string, 16),
	}
	for _, key := range gated {
		f.gates[key] = make(chan struct{})
	}
	return f
}

func (f *slowFiles) Start(
	_ context.Context,
	key string,
) error {
	f.entered <- key
	if gate, gated := f.gates[key]; gated {
		<-gate
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.refusal != nil {
		return f.refusal
	}
	f.live++
	return nil
}

func (f *slowFiles) Stop(
	_ context.Context,
	key string,
) {
	f.mu.Lock()
	f.live--
	f.mu.Unlock()
	f.stopped <- key
}

func (f *slowFiles) watches() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.live
}

func (f *slowFiles) recover() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refusal = nil
}

func TestHubSession_AFilesScopeWhoseWatchCannotStartIsRefusedAndRetried(t *testing.T) {
	files := newSlowFiles()
	files.refusal = fmt.Errorf("walk: %w", problem.New(problem.WatchLimit, "no watches left"))
	rig := newHubRig(t, nil, files)
	client := rig.connect(t)

	client.sub(t, "files:t1")
	refused := client.socket.frame(t)

	assert.Equal(t, wire.FrameClosed, refused.T)
	assert.Equal(t, wire.ReasonRefused, refused.Reason)
	assert.Equal(t, "files:t1", refused.Scope)
	assert.Equal(t, problem.WatchLimit, refused.Problem.Code)
	files.recover()
	client.sub(t, "files:t1")
	client.synced(t, "files:t1")
	assert.Equal(t, 1, files.watches())
	client.leave(t)
	assert.Zero(t, files.watches())
}

func TestHubSession_OtherScopesAreAnsweredWhileAFilesScopeStarts(t *testing.T) {
	files := newSlowFiles("t1")
	rig := newHubRig(t, nil, files)
	client := rig.connect(t)

	client.sub(t, "files:t1")
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")
	client.sub(t, "files:t2")
	client.synced(t, "files:t2")
	close(files.gates["t1"])

	client.synced(t, "files:t1")
	client.leave(t)
	assert.Zero(t, files.watches())
}

func TestHubSession_AFilesScopeUnsubscribedWhileStartingSaysNothingAndHoldsNothing(t *testing.T) {
	files := newSlowFiles("t1")
	rig := newHubRig(t, nil, files)
	client := rig.connect(t)
	client.sub(t, "files:t1")
	<-files.entered

	client.unsub(t, "files:t1")
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")
	close(files.gates["t1"])

	require.Equal(t, "t1", <-files.stopped)
	client.sub(t, "space:s2")
	assert.Equal(t, "space:s2", client.socket.frame(t).Scope)
	client.leave(t)
	assert.Zero(t, files.watches())
}

func TestHubSession_ADisconnectDoesNotWaitForAFilesScopeToStart(t *testing.T) {
	files := newSlowFiles("t1")
	rig := newHubRig(t, nil, files)
	client := rig.connect(t)
	client.sub(t, "files:t1")
	<-files.entered

	client.leave(t)
	close(files.gates["t1"])

	require.Equal(t, "t1", <-files.stopped)
	assert.Zero(t, files.watches())
}

func TestHubSession_AFilesScopeSubscribedAgainWhileStartingSyncsOnce(t *testing.T) {
	files := newSlowFiles("t1")
	rig := newHubRig(t, nil, files)
	client := rig.connect(t)
	client.sub(t, "files:t1")
	<-files.entered

	client.unsub(t, "files:t1")
	client.sub(t, "files:t1")
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")
	close(files.gates["t1"])

	client.synced(t, "files:t1")
	assert.Equal(t, 1, files.watches())
	client.sub(t, "space:s2")
	assert.Equal(t, "space:s2", client.socket.frame(t).Scope)
	client.leave(t)
	assert.Zero(t, files.watches())
}

func TestHubSession_AnotherClientSyncsWhenTheFirstLeavesDuringTheStart(t *testing.T) {
	files := newSlowFiles("t1")
	rig := newHubRig(t, nil, files)
	first, second := rig.connect(t), rig.connect(t)
	first.sub(t, "files:t1")
	<-files.entered
	second.sub(t, "files:t1")
	second.sub(t, "space:s1")
	second.synced(t, "space:s1")

	first.leave(t)
	close(files.gates["t1"])

	second.synced(t, "files:t1")
	assert.Equal(t, 1, files.watches())
	second.leave(t)
	assert.Zero(t, files.watches())
}
