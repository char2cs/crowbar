package hub_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/doc"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/emitter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/files"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/filter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/follow"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/hub"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/lsp"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/operation"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/space"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/spaces"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/thread"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/viewer"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/bus"

	"sync/atomic"
)

var (
	_ dispatch.HandlerHub            = (*hub.Hub)(nil)
	_ join.HubBus                    = (*bus.Bus)(nil)
	_ emitter.PresenceEmitter        = (*bus.Bus)(nil)
	_ presence.PresenceSink          = (*hub.Sessions)(nil)
	_ presence.PresenceHolder        = (*refcount.Refcount)(nil)
	_ refcount.RefcountResource      = (*viewer.Viewers)(nil)
	_ read.ReadReader                = (*space.SourceSpace)(nil)
	_ read.ReadReader                = (*spaces.SourceSpaces)(nil)
	_ read.ReadReader                = (*operation.SourceOperations)(nil)
	_ read.ReadReader                = (*files.SourceFiles)(nil)
	_ read.ReadReader                = (*lsp.SourceLsp)(nil)
	_ read.ReadReader                = (*doc.SourceDoc)(nil)
	_ follow.FollowAttacher          = (*thread.SourceThread)(nil)
	_ scope.ScopeGate                = (*files.SourceFiles)(nil)
	_ scope.ScopeGate                = (*doc.SourceDoc)(nil)
	_ spaces.SourceSpacesHead        = (*fakeHubHead)(nil)
	_ operation.SourceOperationsHead = (*fakeHubHead)(nil)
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
	cursor read.ReadCursor
	err    error
}

func (h *fakeHubHead) Head(
	context.Context,
) (
	cursor read.ReadCursor,
	err error,
) {
	return h.cursor, h.err
}

type fakeHubDeltas struct {
	mu     sync.Mutex
	err    error
	scopes []scope.Scope
	out    []read.ReadDelta
}

func (d *fakeHubDeltas) Deltas(
	_ context.Context,
	scope scope.Scope,
	_ event.Fact,
) (
	deltas []read.ReadDelta,
	err error,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.scopes = append(d.scopes, scope)
	return d.out, d.err
}

type hubRig struct {
	hub     *hub.Hub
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
	chat follow.FollowAttacher,
) (
	rig *hubRig,
) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	rig = &hubRig{
		bus:     &fakeHubBus{},
		head:    &fakeHubHead{cursor: read.ReadCursor{"outbox": 9}},
		emitter: &fakeEmitter{},
		runs:    &fakeRuns{},
		reader:  &fakeReader{},
		spaces:  &fakeReader{},
		deltas:  &fakeHubDeltas{},
		cancel:  cancel,
	}
	sessions := hub.NewSessions()
	holder := refcount.NewRefcount(map[scope.ScopeKind][]refcount.RefcountResource{
		scope.ScopeChat: {viewer.NewViewers(rig.runs, rig.emitter)},
	})
	presence := presence.NewPresence(holder, rig.emitter, sessions)
	hub, err := hub.NewHub(
		ctx,
		rig.bus,
		rig.head,
		filter.NewScopeAdmission(nil),
		presence,
		sessions,
		map[scope.ScopeKind]read.ReadReader{scope.ScopeSpace: rig.reader, scope.ScopeSpaces: rig.spaces},
		map[scope.ScopeKind]join.HubDeltas{scope.ScopeSpace: rig.deltas},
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
	go func() { result <- dispatch.Serve(t.Context(), socket, r.hub) }()
	client = &hubClient{socket: socket, done: result}
	require.Equal(t, event.FrameReady, client.socket.frame(t).T)
	return client
}

func (c *hubClient) sub(
	t testing.TB,
	scope string,
) {
	t.Helper()
	c.socket.request(t, event.Request{Op: event.OpSub, Scope: scope})
}

func (c *hubClient) unsub(
	t *testing.T,
	scope string,
) {
	t.Helper()
	c.socket.request(t, event.Request{Op: event.OpUnsub, Scope: scope})
}

func (c *hubClient) synced(
	t testing.TB,
	scope string,
) {
	t.Helper()
	for frame := c.socket.frame(t); ; frame = c.socket.frame(t) {
		if frame.T == event.FrameSynced {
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
	t testing.TB,
	req event.Request,
) {
	t.Helper()
	raw, err := json.Marshal(req)
	require.NoError(t, err)
	select {
	case f.in <- raw:
	case <-f.closed:
		require.FailNow(t, "closed before the request")
	}
}

func (f *fakeSocket) frame(
	t testing.TB,
) (
	frame event.Frame,
) {
	t.Helper()
	require.NoError(t, json.Unmarshal(<-f.out, &frame))
	return frame
}

func (f *fakeSocket) discard() {
	for {
		select {
		case <-f.out:
		case <-f.closed:
			return
		}
	}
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
	frames []event.Frame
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
	emit func(f event.Frame),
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

type fakeReader struct {
	calls   atomic.Int32
	gate    chan struct{}
	snap    read.ReadSnapshot
	err     error
	panicky bool
}

func (r *fakeReader) Read(
	_ context.Context,
	_ string,
) (
	snap read.ReadSnapshot,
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

func row() event.Frame {
	return event.Frame{T: event.FrameRow, Kind: "row"}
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
			hub, err := hub.NewHub(
				t.Context(),
				tt.bus,
				tt.head,
				filter.NewScopeAdmission(nil),
				presence.NewPresence(refcount.NewRefcount(nil), &fakeEmitter{}, sessions),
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
	go func() { _ = dispatch.Serve(t.Context(), first, rig.hub) }()
	go func() { _ = dispatch.Serve(t.Context(), second, rig.hub) }()

	one, two := first.frame(t), second.frame(t)

	assert.Equal(t, event.FrameReady, one.T)
	assert.NotEmpty(t, one.Epoch)
	assert.Equal(t, one.Epoch, two.Epoch)
}

func TestHub_AnotherHubSaysReadyWithAnotherEpoch(t *testing.T) {
	first, second := newHubRig(t, nil), newHubRig(t, nil)
	one, two := newFakeSocket(), newFakeSocket()
	go func() { _ = dispatch.Serve(t.Context(), one, first.hub) }()
	go func() { _ = dispatch.Serve(t.Context(), two, second.hub) }()

	assert.NotEqual(t, one.frame(t).Epoch, two.frame(t).Epoch)
}

func TestHub_OpenRefusesAfterShutdown(t *testing.T) {
	rig := newHubRig(t, nil)
	rig.cancel()

	err := dispatch.Serve(t.Context(), newFakeSocket(), rig.hub)

	require.ErrorIs(t, err, hub.ErrHubClosed)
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
		chat  follow.FollowAttacher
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

			assert.Equal(t, event.FrameClosed, frame.T)
			assert.Equal(t, event.ReasonRefused, frame.Reason)
			assert.Equal(t, tt.scope, frame.Scope)
			assert.Empty(t, rig.emitter.names())
		})
	}
}
