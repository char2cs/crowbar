package presence_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/viewer"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type fakeSink struct {
	mu     sync.Mutex
	frames []wire.Frame
}

func (f *fakeSink) Publish(
	frame wire.Frame,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.frames = append(f.frames, frame)
}

type presenceRig struct {
	presence *presence.Registry
	emitter  *fakeEmitter
	runs     *fakeRuns
	sink     *fakeSink
}

func newPresenceRig() presenceRig {
	emitter, runs, sink := &fakeEmitter{}, &fakeRuns{}, &fakeSink{}
	holder := refcount.New(map[subscription.Kind][]refcount.Resource{
		subscription.Chat: {viewer.New(runs, emitter)},
	})
	return presenceRig{presence: presence.New(holder, emitter, sink), emitter: emitter, runs: runs, sink: sink}
}

func spaceOne() subscription.Scope {
	return subscription.Scope{Kind: subscription.Space, Key: "s1"}
}

type fakeEmitter struct {
	mu    sync.Mutex
	err   error
	facts []event.Fact
}

func (f *fakeEmitter) Append(
	_ context.Context,
	fact event.Fact,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.facts = append(f.facts, fact)
	return nil
}

func (f *fakeEmitter) names() (names []event.Name) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, fact := range f.facts {
		names = append(names, fact.Name)
	}
	return names
}

type fakeRuns struct {
	calls []string
}

func (f *fakeRuns) Viewed(
	threadID string,
) {
	f.calls = append(f.calls, "viewed:"+threadID)
}

func (f *fakeRuns) Unviewed(
	ctx context.Context,
	threadID string,
) {
	f.calls = append(f.calls, "unviewed:"+threadID)
	if ctx.Err() != nil {
		f.calls = append(f.calls, "cancelled")
	}
}

func threadScope(key string) subscription.Scope {
	return subscription.Scope{Kind: subscription.Chat, Key: key}
}

func TestPresence_SpaceOpensOnTheFirstSubscriberAndClosesOnTheLast(t *testing.T) {
	orders := [][3]int{{0, 1, 2}, {2, 1, 0}, {1, 0, 2}, {1, 2, 0}, {0, 2, 1}, {2, 0, 1}}
	for _, order := range orders {
		rig := newPresenceRig()
		scope := spaceOne()
		members := []*presence.Member{
			presence.NewMember(rig.presence),
			presence.NewMember(rig.presence),
			presence.NewMember(rig.presence),
		}
		for _, i := range order {
			require.NoError(t, members[i].Join(t.Context(), scope))
		}
		assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())

		for n, i := range order {
			members[i].Leave(t.Context(), scope)
			assert.Equal(t, n == len(order)-1, len(rig.emitter.names()) == 2)
		}

		assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceClosed}, rig.emitter.names())
		assert.Equal(t, "s1", rig.emitter.facts[1].Target)
	}
}

func TestPresence_SpaceCanReopenAfterClosing(t *testing.T) {
	rig := newPresenceRig()
	scope := spaceOne()

	require.NoError(t, rig.presence.Join(t.Context(), scope))
	rig.presence.Leave(t.Context(), scope)
	require.NoError(t, rig.presence.Join(t.Context(), scope))

	assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceClosed, event.SpaceOpened}, rig.emitter.names())
}

func TestPresence_ChatViewersDriveTheThreadAndTheAgent(t *testing.T) {
	rig := newPresenceRig()
	scope := threadScope("th1")

	require.NoError(t, rig.presence.Join(t.Context(), scope))
	require.NoError(t, rig.presence.Join(t.Context(), scope))
	rig.presence.Leave(t.Context(), scope)
	assert.Equal(t, []string{"viewed:th1"}, rig.runs.calls)
	rig.presence.Leave(t.Context(), scope)

	assert.Equal(t, []event.Name{event.ThreadOpened, event.ThreadClosed}, rig.emitter.names())
	assert.Equal(t, []string{"viewed:th1", "unviewed:th1"}, rig.runs.calls)
}

func TestPresence_ChatCountsReachTheSpacesScope(t *testing.T) {
	rig := newPresenceRig()
	scope := threadScope("th1")

	require.NoError(t, rig.presence.Join(t.Context(), scope))
	require.NoError(t, rig.presence.Join(t.Context(), scope))
	assert.Equal(t, []wire.Frame{
		{T: wire.FrameEntity, Scope: "spaces", Kind: "presence", ID: "th1", Data: []byte(`{"viewers":2}`)},
	}, rig.presence.Rows())
	rig.presence.Leave(t.Context(), scope)
	rig.presence.Leave(t.Context(), scope)

	require.Len(t, rig.sink.frames, 4)
	assert.JSONEq(t, `{"viewers":1}`, string(rig.sink.frames[0].Data))
	assert.JSONEq(t, `{"viewers":2}`, string(rig.sink.frames[1].Data))
	assert.JSONEq(t, `{"viewers":1}`, string(rig.sink.frames[2].Data))
	assert.True(t, rig.sink.frames[3].Gone)
	assert.Equal(t, "spaces", rig.sink.frames[3].Scope)
	assert.Empty(t, rig.presence.Rows())
}

func TestPresence_RowsListEveryViewedChatInOrder(t *testing.T) {
	rig := newPresenceRig()

	require.NoError(t, rig.presence.Join(t.Context(), threadScope("b")))
	require.NoError(t, rig.presence.Join(t.Context(), threadScope("a")))
	require.NoError(t, rig.presence.Join(t.Context(), spaceOne()))

	rows := rig.presence.Rows()
	require.Len(t, rows, 2)
	assert.Equal(t, []string{"a", "b"}, []string{rows[0].ID, rows[1].ID})
}

func TestPresence_FailedJoinsCountNothing(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		scope subscription.Scope
	}{
		{"space opened cannot be recorded", spaceOne()},
		{"thread opened cannot be recorded", threadScope("th1")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newPresenceRig()
			rig.emitter.err = boom

			require.ErrorIs(t, rig.presence.Join(t.Context(), tt.scope), boom)
			rig.presence.Leave(t.Context(), tt.scope)

			assert.Empty(t, rig.runs.calls)
			assert.Empty(t, rig.sink.frames)
			assert.Empty(t, rig.presence.Rows())
		})
	}
}

func TestPresence_SpaceClosedFailureStillReleasesTheLastSubscriber(t *testing.T) {
	rig := newPresenceRig()
	scope := spaceOne()
	require.NoError(t, rig.presence.Join(t.Context(), scope))
	rig.emitter.err = errors.New("boom")

	rig.presence.Leave(t.Context(), scope)
	rig.emitter.err = nil
	require.NoError(t, rig.presence.Join(t.Context(), scope))

	assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceOpened}, rig.emitter.names())
}

func TestPresence_LeavingAScopeNeverJoinedIsANoop(t *testing.T) {
	rig := newPresenceRig()

	rig.presence.Leave(t.Context(), threadScope("th1"))

	assert.Empty(t, rig.runs.calls)
	assert.Empty(t, rig.sink.frames)
}

type liveEmitter struct {
	mu    sync.Mutex
	facts []event.Fact
}

func (l *liveEmitter) Append(
	ctx context.Context,
	fact event.Fact,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.facts = append(l.facts, fact)
	return nil
}

type gatedResource struct {
	gated   string
	entered chan struct{}
	release chan struct{}
}

func (g *gatedResource) Start(
	_ context.Context,
	key string,
) error {
	if key != g.gated {
		return nil
	}
	close(g.entered)
	<-g.release
	return nil
}

func (g *gatedResource) Stop(
	_ context.Context,
	_ string,
) {
}

func TestPresence_LeaveRecordsTheCloseWhenTheClientContextIsGone(t *testing.T) {
	emitter := &liveEmitter{}
	members := presence.New(
		refcount.New(map[subscription.Kind][]refcount.Resource{}),
		emitter,
		&fakeSink{},
	)
	require.NoError(t, members.Join(t.Context(), spaceOne()))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	members.Leave(ctx, spaceOne())

	require.Len(t, emitter.facts, 2)
	assert.Equal(t, event.SpaceClosed, emitter.facts[1].Name)
}

func TestPresence_ASlowStartDoesNotBlockOtherScopes(t *testing.T) {
	gate := &gatedResource{gated: "slow", entered: make(chan struct{}), release: make(chan struct{})}
	members := presence.New(
		refcount.New(map[subscription.Kind][]refcount.Resource{subscription.Chat: {gate}}),
		&fakeEmitter{},
		&fakeSink{},
	)
	var group errgroup.Group
	group.Go(func() error { return members.Join(t.Context(), threadScope("slow")) })
	<-gate.entered

	require.NoError(t, members.Join(t.Context(), threadScope("fast")))
	members.Leave(t.Context(), threadScope("fast"))
	assert.Empty(t, members.Rows())

	close(gate.release)
	require.NoError(t, group.Wait())
	assert.Len(t, members.Rows(), 1)
}
