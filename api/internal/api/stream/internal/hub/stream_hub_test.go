package hub_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/hub"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/viewer"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/filter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/follow"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
)

var (
	_ join.Bus         = (*bus.Bus)(nil)
	_ presence.Emitter = (*bus.Bus)(nil)
	_ topic.Head       = (*fakeHubHead)(nil)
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
	cursor topic.Cursor
	err    error
}

func (h *fakeHubHead) Head(
	context.Context,
) (
	cursor topic.Cursor,
	err error,
) {
	return h.cursor, h.err
}

type fakeHubDeltas struct {
	mu     sync.Mutex
	err    error
	scopes []subscription.Scope
	out    []topic.Delta
}

func (d *fakeHubDeltas) Deltas(
	_ context.Context,
	scope subscription.Scope,
	_ event.Fact,
) (
	deltas []topic.Delta,
	err error,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.scopes = append(d.scopes, scope)
	return d.out, d.err
}

type hubRig struct {
	hub     hub.Hub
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
	tb testing.TB,
	chat follow.Attacher,
	files ...refcount.Resource,
) (
	rig *hubRig,
) {
	tb.Helper()
	ctx, cancel := context.WithCancel(tb.Context())
	tb.Cleanup(cancel)
	rig = &hubRig{
		bus:     &fakeHubBus{},
		head:    &fakeHubHead{cursor: topic.Cursor{"outbox": 9}},
		emitter: &fakeEmitter{},
		runs:    &fakeRuns{},
		reader:  &fakeReader{},
		spaces:  &fakeReader{},
		deltas:  &fakeHubDeltas{},
		cancel:  cancel,
	}
	sessions := hub.NewSessions()
	holder := refcount.New(map[subscription.Kind][]refcount.Resource{
		subscription.Chat:  {viewer.New(rig.runs, rig.emitter)},
		subscription.Files: files,
	})
	members := presence.New(holder, rig.emitter, sessions)
	streamHub, err := hub.New(
		ctx,
		rig.bus,
		rig.head,
		filter.NewAdmission(nil),
		members,
		sessions,
		readersOf(rig, files),
		map[subscription.Kind]join.Deltas{subscription.Space: rig.deltas},
		chat,
	)
	require.NoError(tb, err)
	rig.hub = streamHub
	return rig
}

func readersOf(
	rig *hubRig,
	files []refcount.Resource,
) (
	readers map[subscription.Kind]topic.Source,
) {
	readers = map[subscription.Kind]topic.Source{subscription.Space: rig.reader, subscription.Spaces: rig.spaces}
	if len(files) > 0 {
		readers[subscription.Files] = &fakeReader{}
	}
	return readers
}

func (r *hubRig) connect(
	tb testing.TB,
) (
	client *hubClient,
) {
	tb.Helper()
	socket := newFakeSocket()
	result := make(chan error, 1)
	go func() { result <- transport.Serve(tb.Context(), socket, r.hub) }()
	client = &hubClient{socket: socket, done: result}
	require.Equal(tb, wire.FrameReady, client.socket.frame(tb).T)
	return client
}

func (c *hubClient) sub(
	tb testing.TB,
	scope string,
) {
	tb.Helper()
	c.socket.request(tb, wire.Request{Op: wire.OpSub, Scope: scope})
}

func (c *hubClient) unsub(
	t *testing.T,
	scope string,
) {
	t.Helper()
	c.socket.request(t, wire.Request{Op: wire.OpUnsub, Scope: scope})
}

func (c *hubClient) synced(
	tb testing.TB,
	scope string,
) {
	tb.Helper()
	for frame := c.socket.frame(tb); ; frame = c.socket.frame(tb) {
		if frame.T == wire.FrameSynced {
			require.Equal(tb, scope, frame.Scope)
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

var errPeerGone = errors.New("peer gone")

type fakeSocket struct {
	in       chan json.RawMessage
	readErr  chan error
	out      chan []byte
	started  chan struct{}
	writeErr error
	closed   chan struct{}
	code     chan int
}

func newFakeSocket() *fakeSocket {
	return &fakeSocket{
		in:      make(chan json.RawMessage),
		readErr: make(chan error),
		out:     make(chan []byte),
		started: make(chan struct{}, 1),
		closed:  make(chan struct{}),
		code:    make(chan int, 1),
	}
}

func (f *fakeSocket) ReadJSON(
	v any,
) error {
	select {
	case raw := <-f.in:
		return json.Unmarshal(raw, v)
	case err := <-f.readErr:
		return err
	case <-f.closed:
		return errPeerGone
	}
}

func (f *fakeSocket) WriteJSON(
	v any,
) error {
	if f.writeErr != nil {
		return f.writeErr
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	select {
	case f.started <- struct{}{}:
	default:
	}
	select {
	case f.out <- raw:
		return nil
	case <-f.closed:
		return errPeerGone
	}
}

func (f *fakeSocket) CloseWith(
	code int,
	_ string,
) error {
	f.code <- code
	close(f.closed)
	return nil
}

func (f *fakeSocket) request(
	tb testing.TB,
	req wire.Request,
) {
	tb.Helper()
	raw, err := json.Marshal(req)
	require.NoError(tb, err)
	select {
	case f.in <- raw:
	case <-f.closed:
		require.FailNow(tb, "closed before the request")
	}
}

func (f *fakeSocket) frame(
	tb testing.TB,
) (
	frame wire.Frame,
) {
	tb.Helper()
	require.NoError(tb, json.Unmarshal(<-f.out, &frame))
	return frame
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

type scriptedSource struct {
	frames []wire.Frame
	err    error
	since  int64
	key    string
	cancel context.CancelFunc
	panics bool
}

func (s *scriptedSource) Attach(
	_ context.Context,
	key string,
	since int64,
	emit func(f wire.Frame),
) error {
	s.key, s.since = key, since
	if s.panics {
		empty := []int{}
		_ = empty[len(key)]
	}
	for _, f := range s.frames {
		emit(f)
	}
	if s.cancel != nil {
		s.cancel()
	}
	return s.err
}

func entity(
	id string,
) wire.Frame {
	return wire.Frame{T: wire.FrameEntity, Kind: "folder", ID: id}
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

type fakeReader struct {
	calls   atomic.Int32
	gate    chan struct{}
	snap    topic.Snapshot
	err     error
	panicky bool
}

func (r *fakeReader) Read(
	_ context.Context,
	_ string,
) (
	snap topic.Snapshot,
	err error,
) {
	r.calls.Add(1)
	if r.gate != nil {
		<-r.gate
	}
	if r.panicky {
		empty := []int{}
		_ = empty[len(r.snap.Unread)]
	}
	return r.snap, r.err
}

func row() wire.Frame {
	return wire.Frame{T: wire.FrameRow, Kind: "row"}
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
			sessions := hub.NewSessions()
			streamHub, err := hub.New(
				t.Context(),
				tt.bus,
				tt.head,
				filter.NewAdmission(nil),
				presence.New(refcount.New(nil), &fakeEmitter{}, sessions),
				sessions,
				nil,
				nil,
				nil,
			)

			require.ErrorIs(t, err, tt.want)
			assert.Nil(t, streamHub)
		})
	}
}

func TestHub_OpenSaysReadyWithOneEpochForEveryClient(t *testing.T) {
	rig := newHubRig(t, nil)
	first, second := newFakeSocket(), newFakeSocket()
	go func() { _ = transport.Serve(t.Context(), first, rig.hub) }()
	go func() { _ = transport.Serve(t.Context(), second, rig.hub) }()

	one, two := first.frame(t), second.frame(t)

	assert.Equal(t, wire.FrameReady, one.T)
	assert.NotEmpty(t, one.Epoch)
	assert.Equal(t, one.Epoch, two.Epoch)
}

func TestHub_AnotherHubSaysReadyWithAnotherEpoch(t *testing.T) {
	first, second := newHubRig(t, nil), newHubRig(t, nil)
	one, two := newFakeSocket(), newFakeSocket()
	go func() { _ = transport.Serve(t.Context(), one, first.hub) }()
	go func() { _ = transport.Serve(t.Context(), two, second.hub) }()

	assert.NotEqual(t, one.frame(t).Epoch, two.frame(t).Epoch)
}

func TestHub_OpenRefusesAfterShutdown(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.cancel()

	err := transport.Serve(t.Context(), newFakeSocket(), rig.hub)

	require.ErrorIs(t, err, hub.ErrClosed)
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
		chat  follow.Attacher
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
