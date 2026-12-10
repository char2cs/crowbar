package stream_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type fakeSink struct {
	mu     sync.Mutex
	frames []event.Frame
}

func (f *fakeSink) Publish(
	frame event.Frame,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.frames = append(f.frames, frame)
}

type presenceRig struct {
	presence *stream.Presence
	emitter  *fakeEmitter
	runs     *fakeRuns
	sink     *fakeSink
}

func newPresenceRig() presenceRig {
	emitter, runs, sink := &fakeEmitter{}, &fakeRuns{}, &fakeSink{}
	holder := stream.NewRefcount(map[stream.ScopeKind][]stream.RefcountResource{
		stream.ScopeChat: {stream.NewViewers(runs, emitter)},
	})
	return presenceRig{presence: stream.NewPresence(holder, emitter, sink), emitter: emitter, runs: runs, sink: sink}
}

func spaceOne() stream.Scope {
	return stream.Scope{Kind: stream.ScopeSpace, Key: "s1"}
}

func TestPresence_SpaceOpensOnTheFirstSubscriberAndClosesOnTheLast(t *testing.T) {
	orders := [][3]int{{0, 1, 2}, {2, 1, 0}, {1, 0, 2}, {1, 2, 0}, {0, 2, 1}, {2, 0, 1}}
	for _, order := range orders {
		rig := newPresenceRig()
		scope := spaceOne()
		members := []*stream.PresenceMember{
			stream.NewPresenceMember(rig.presence),
			stream.NewPresenceMember(rig.presence),
			stream.NewPresenceMember(rig.presence),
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

	assert.Equal(t, []event.Name{event.ThreadOpened}, rig.emitter.names())
	assert.Equal(t, []string{"viewed:th1", "unviewed:th1"}, rig.runs.calls)
}

func TestPresence_ChatCountsReachTheSpacesScope(t *testing.T) {
	rig := newPresenceRig()
	scope := threadScope("th1")

	require.NoError(t, rig.presence.Join(t.Context(), scope))
	require.NoError(t, rig.presence.Join(t.Context(), scope))
	assert.Equal(t, []event.Frame{
		{T: event.FrameEntity, Scope: "spaces", Kind: "presence", ID: "th1", Data: []byte(`{"viewers":2}`)},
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
		scope stream.Scope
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
