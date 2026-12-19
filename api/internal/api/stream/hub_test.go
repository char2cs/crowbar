package stream_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
)

var (
	_ stream.HandlerHub           = (*stream.Hub)(nil)
	_ stream.HubBus               = (*bus.Bus)(nil)
	_ stream.PresenceEmitter      = (*bus.Bus)(nil)
	_ stream.PresenceSink         = (*stream.Sessions)(nil)
	_ stream.PresenceHolder       = (*stream.Refcount)(nil)
	_ stream.RefcountResource     = (*stream.Viewers)(nil)
	_ stream.ReadReader           = (*stream.SourceSpace)(nil)
	_ stream.ReadReader           = (*stream.SourceSpaces)(nil)
	_ stream.ReadReader           = (*stream.SourceOperations)(nil)
	_ stream.ReadReader           = (*stream.SourceFiles)(nil)
	_ stream.ReadReader           = (*stream.SourceLsp)(nil)
	_ stream.ReadReader           = (*stream.SourceDoc)(nil)
	_ stream.FollowAttacher       = (*stream.SourceThread)(nil)
	_ stream.ScopeGate            = (*stream.SourceFiles)(nil)
	_ stream.ScopeGate            = (*stream.SourceDoc)(nil)
	_ stream.SourceSpacesHead     = (*fakeHubHead)(nil)
	_ stream.SourceOperationsHead = (*fakeHubHead)(nil)
)

var errBusDown = errors.New("bus down")

type fakeHubBus struct {
	mu      sync.Mutex
	err     error
	name    string
	from    map[string]int64
	handler func(ctx context.Context, fact event.Fact) error
}

func (b *fakeHubBus) Subscribe(
	_ context.Context,
	subscriber string,
	from map[string]int64,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.err != nil {
		return b.err
	}
	b.name, b.from, b.handler = subscriber, from, handler
	return nil
}

func (b *fakeHubBus) fire(
	ctx context.Context,
	fact event.Fact,
) error {
	b.mu.Lock()
	handler := b.handler
	b.mu.Unlock()
	return handler(ctx, fact)
}

type fakeHubHead struct {
	cursor stream.ReadCursor
	err    error
}

func (h *fakeHubHead) Head(
	context.Context,
) (
	cursor stream.ReadCursor,
	err error,
) {
	return h.cursor, h.err
}

type fakeHubDeltas struct {
	mu     sync.Mutex
	err    error
	scopes []stream.Scope
	out    []stream.ReadDelta
}

func (d *fakeHubDeltas) Deltas(
	_ context.Context,
	scope stream.Scope,
	_ event.Fact,
) (
	deltas []stream.ReadDelta,
	err error,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.scopes = append(d.scopes, scope)
	return d.out, d.err
}

type hubRig struct {
	hub     *stream.Hub
	bus     *fakeHubBus
	head    *fakeHubHead
	emitter *fakeEmitter
	runs    *fakeRuns
	reader  *fakeReader
	spaces  *fakeReader
	deltas  *fakeHubDeltas
	cancel  context.CancelFunc
}

type hubClient struct {
	socket *fakeSocket
	done   <-chan error
}

func newHubRig(
	t testing.TB,
	chat stream.FollowAttacher,
) (
	rig *hubRig,
) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	rig = &hubRig{
		bus:     &fakeHubBus{},
		head:    &fakeHubHead{cursor: stream.ReadCursor{"outbox": 9}},
		emitter: &fakeEmitter{},
		runs:    &fakeRuns{},
		reader:  &fakeReader{},
		spaces:  &fakeReader{},
		deltas:  &fakeHubDeltas{},
		cancel:  cancel,
	}
	sessions := stream.NewSessions()
	holder := stream.NewRefcount(map[stream.ScopeKind][]stream.RefcountResource{
		stream.ScopeChat: {stream.NewViewers(rig.runs, rig.emitter)},
	})
	presence := stream.NewPresence(holder, rig.emitter, sessions)
	hub, err := stream.NewHub(
		ctx,
		rig.bus,
		rig.head,
		stream.NewScopeAdmission(nil),
		presence,
		sessions,
		map[stream.ScopeKind]stream.ReadReader{stream.ScopeSpace: rig.reader, stream.ScopeSpaces: rig.spaces},
		map[stream.ScopeKind]stream.HubDeltas{stream.ScopeSpace: rig.deltas},
		chat,
	)
	require.NoError(t, err)
	rig.hub = hub
	return rig
}

func (r *hubRig) connect(
	t testing.TB,
) (
	client *hubClient,
) {
	t.Helper()
	socket := newFakeSocket()
	result := make(chan error, 1)
	go func() { result <- stream.Serve(t.Context(), socket, r.hub) }()
	client = &hubClient{socket: socket, done: result}
	require.Equal(t, wire.FrameReady, client.socket.frame(t).T)
	return client
}

func (c *hubClient) sub(
	t testing.TB,
	scope string,
) {
	t.Helper()
	c.socket.request(t, wire.Request{Op: wire.OpSub, Scope: scope})
}

func (c *hubClient) unsub(
	t *testing.T,
	scope string,
) {
	t.Helper()
	c.socket.request(t, wire.Request{Op: wire.OpUnsub, Scope: scope})
}

func (c *hubClient) synced(
	t testing.TB,
	scope string,
) {
	t.Helper()
	for frame := c.socket.frame(t); ; frame = c.socket.frame(t) {
		if frame.T == wire.FrameSynced {
			require.Equal(t, scope, frame.Scope)
			return
		}
	}
}

func (c *hubClient) leave(
	t *testing.T,
) {
	t.Helper()
	c.socket.readErr <- errPeerGone
	require.ErrorIs(t, <-c.done, errPeerGone)
}

func TestNewHub_SubscribesToTheBusFromTheLogHead(t *testing.T) {
	rig := newHubRig(t, nil)

	assert.Equal(t, "stream", rig.bus.name)
	assert.Equal(t, map[string]int64{"outbox": 9}, rig.bus.from)
}

func TestNewHub_Failures(t *testing.T) {
	tests := []struct {
		name string
		head *fakeHubHead
		bus  *fakeHubBus
		want error
	}{
		{"head unreadable", &fakeHubHead{err: errBusDown}, &fakeHubBus{}, errBusDown},
		{"bus refuses", &fakeHubHead{}, &fakeHubBus{err: errBusDown}, errBusDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessions := stream.NewSessions()
			hub, err := stream.NewHub(
				t.Context(),
				tt.bus,
				tt.head,
				stream.NewScopeAdmission(nil),
				stream.NewPresence(stream.NewRefcount(nil), &fakeEmitter{}, sessions),
				sessions,
				nil,
				nil,
				nil,
			)

			require.ErrorIs(t, err, tt.want)
			assert.Nil(t, hub)
		})
	}
}

func TestHub_OpenSaysReadyWithOneEpochForEveryClient(t *testing.T) {
	rig := newHubRig(t, nil)
	first, second := newFakeSocket(), newFakeSocket()
	go func() { _ = stream.Serve(t.Context(), first, rig.hub) }()
	go func() { _ = stream.Serve(t.Context(), second, rig.hub) }()

	one, two := first.frame(t), second.frame(t)

	assert.Equal(t, wire.FrameReady, one.T)
	assert.NotEmpty(t, one.Epoch)
	assert.Equal(t, one.Epoch, two.Epoch)
}

func TestHub_AnotherHubSaysReadyWithAnotherEpoch(t *testing.T) {
	first, second := newHubRig(t, nil), newHubRig(t, nil)
	one, two := newFakeSocket(), newFakeSocket()
	go func() { _ = stream.Serve(t.Context(), one, first.hub) }()
	go func() { _ = stream.Serve(t.Context(), two, second.hub) }()

	assert.NotEqual(t, one.frame(t).Epoch, two.frame(t).Epoch)
}

func TestHub_OpenRefusesAfterShutdown(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.cancel()

	err := stream.Serve(t.Context(), newFakeSocket(), rig.hub)

	require.ErrorIs(t, err, stream.ErrHubClosed)
}

func TestHub_DisconnectReleasesEveryScopeTheClientHeld(t *testing.T) {
	rig := newHubRig(t, &scriptedSource{})
	first, second := rig.connect(t), rig.connect(t)
	first.sub(t, "space:s1")
	first.synced(t, "space:s1")
	second.sub(t, "space:s1")
	second.synced(t, "space:s1")

	first.leave(t)
	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
	second.leave(t)

	assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceClosed}, rig.emitter.names())
}

func TestHub_AScopeWithoutASourceIsRefused(t *testing.T) {
	tests := []struct {
		name  string
		scope string
		chat  stream.FollowAttacher
	}{
		{"no reader for files", "files:w1", &scriptedSource{}},
		{"no chat source", "chat:t1", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newHubRig(t, tt.chat)
			client := rig.connect(t)

			client.sub(t, tt.scope)
			frame := client.socket.frame(t)

			assert.Equal(t, wire.FrameClosed, frame.T)
			assert.Equal(t, wire.ReasonRefused, frame.Reason)
			assert.Equal(t, tt.scope, frame.Scope)
			assert.Empty(t, rig.emitter.names())
		})
	}
}
