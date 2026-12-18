package apiclient_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/stretchr/testify/require"
)

type apidriverLink struct {
	in    chan []byte
	out   chan []byte
	done  chan struct{}
	once  sync.Once
	calls chan string
}

func newApidriverLink() (l *apidriverLink) {
	l = &apidriverLink{
		in: make(chan []byte, 8), out: make(chan []byte, 8),
		done: make(chan struct{}), calls: make(chan string, 16),
	}
	go l.serve()
	return l
}

func (l *apidriverLink) Send(b []byte) error {
	select {
	case l.out <- b:
		return nil
	case <-l.done:
		return io.ErrClosedPipe
	}
}

func (l *apidriverLink) Recv() (
	[]byte,
	error,
) {
	select {
	case b, ok := <-l.in:
		if !ok {
			return nil, io.EOF
		}
		return b, nil
	case <-l.done:
		return nil, io.EOF
	}
}

func (l *apidriverLink) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *apidriverLink) serve() {
	for l.relay() {
	}
}

func (l *apidriverLink) relay() bool {
	select {
	case b := <-l.out:
		return l.answer(b)
	case <-l.done:
		return false
	}
}

func (l *apidriverLink) answer(b []byte) bool {
	var req struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
		Params struct {
			ID string `json:"id"`
		} `json:"params"`
	}
	if json.Unmarshal(b, &req) != nil {
		return false
	}
	l.calls <- req.Method + ":" + req.Params.ID
	if len(req.ID) == 0 {
		return true
	}
	result := `{}`
	if req.Method == "open" {
		result = `{"id":"s1"}`
	}
	l.in <- []byte(`{"id":` + string(req.ID) + `,"result":` + result + `}`)
	return true
}

func (l *apidriverLink) drop() { close(l.in) }

func (l *apidriverLink) notify(method string) {
	l.in <- []byte(`{"method":"` + method + `","params":{}}`)
}

func (l *apidriverLink) next(
	t *testing.T,
	want string,
) {
	t.Helper()
	select {
	case got := <-l.calls:
		require.Equal(t, want, got)
	case <-time.After(apidriverWait):
		t.Fatalf("timed out waiting for %s", want)
	}
}

type apidriverDialQueue struct {
	mu    sync.Mutex
	links []*apidriverLink
}

func (q *apidriverDialQueue) dial(context.Context) (
	jsonrpcwire.JSONRPCTransport,
	error,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.links) == 0 {
		return nil, errors.New("dial refused")
	}
	next := q.links[0]
	q.links = q.links[1:]
	if next == nil {
		return nil, errors.New("dial refused")
	}
	return next, nil
}

func apidriverDialer(links ...*apidriverLink) apiwire.ApidriverDial {
	queue := &apidriverDialQueue{links: links}
	return queue.dial
}

func reconnectApidriverDescriptor() *descriptor.Descriptor {
	return &descriptor.Descriptor{
		ID: "fake",
		Runtime: descriptor.RuntimeSpec{API: descriptor.APISpec{
			Handshake: descriptor.HandshakeSpec{Call: "hello", Notify: "ready"},
		}},
		Events: map[string]descriptor.EventSpec{
			"prompt": {
				Fresh:  []descriptor.CallStep{{Call: "open", Capture: map[string]string{"session_id": "id"}}},
				Resume: []descriptor.CallStep{{Call: "enter", Send: map[string]any{"id": "{session_id}"}}},
				Action: []descriptor.CallStep{{Call: "say"}},
			},
			"turn_stop":    {API: &descriptor.ChannelBlock{In: descriptor.WireRef{"done"}}},
			"notification": {API: &descriptor.ChannelBlock{In: descriptor.WireRef{"note"}}},
			"turn_failed": {API: &descriptor.ChannelBlock{
				In:  descriptor.WireRef{"failed"},
				Map: descriptor.FieldMap{"reason": descriptor.Paths("why"), "session_id": descriptor.Paths("sid")},
			}},
		},
	}
}

type apidriverSleeper struct {
	slept chan<- time.Duration
}

func (s apidriverSleeper) sleep(
	_ context.Context,
	d time.Duration,
) error {
	s.slept <- d
	return nil
}

type apidriverBlockingDial struct {
	queue     *apidriverDialQueue
	redialing chan struct{}
}

func (b *apidriverBlockingDial) dial(ctx context.Context) (
	jsonrpcwire.JSONRPCTransport,
	error,
) {
	transport, err := b.queue.dial(ctx)
	if err == nil {
		return transport, nil
	}
	close(b.redialing)
	<-ctx.Done()
	return nil, ctx.Err()
}

func apidriverPolicy(
	attempts int,
	slept chan<- time.Duration,
) apiwire.ApidriverReconnect {
	return apiwire.ApidriverReconnect{Max: attempts, Backoff: time.Second, Sleep: apidriverSleeper{slept: slept}.sleep}
}

func startDialedApidriver(
	t *testing.T,
	d *descriptor.Descriptor,
	dial apiwire.ApidriverDial,
	policy apiwire.ApidriverReconnect,
) *apiclient.ApidriverDriver {
	t.Helper()
	drv, err := apiclient.StartApidriverDial(t.Context(), d, dial, policy, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = drv.Close() })
	return drv
}

func apidriverHandshakeCalls(
	t *testing.T,
	l *apidriverLink,
) {
	t.Helper()
	l.next(t, "hello:")
	l.next(t, "ready:")
}

func TestApidriverRedial_DropMidTurnFailsTheTurnThenResumesWithoutReplay(t *testing.T) {
	first, second := newApidriverLink(), newApidriverLink()
	drv := startDialedApidriver(t, reconnectApidriverDescriptor(), apidriverDialer(first, second), apidriverPolicy(3, make(chan time.Duration, 4)))
	apidriverHandshakeCalls(t, first)
	_, err := drv.Dispatch(t.Context(), "prompt", map[string]string{"text": "hi"})
	require.NoError(t, err)
	first.next(t, "open:")
	first.next(t, "say:")

	first.drop()

	ev := nextApidriverEvent(t, drv)
	require.Equal(t, "turn_failed", ev.Canonical)
	var raw map[string]string
	require.NoError(t, json.Unmarshal(ev.Raw, &raw))
	require.Equal(t, "s1", raw["sid"])
	require.NotEmpty(t, raw["why"])
	apidriverHandshakeCalls(t, second)
	second.next(t, "enter:s1")
	second.notify("note")
	require.Equal(t, "notification", nextApidriverEvent(t, drv).Canonical, "the stream continues on the new connection")
	require.Empty(t, second.calls, "the prompt was not replayed")
}

func TestApidriverRedial_IdleDropResumesTheSameSessionWithNoFailureEvent(t *testing.T) {
	first, second := newApidriverLink(), newApidriverLink()
	slept := make(chan time.Duration, 4)
	drv := startDialedApidriver(t, reconnectApidriverDescriptor(), apidriverDialer(first, second), apidriverPolicy(3, slept))
	apidriverHandshakeCalls(t, first)
	_, err := drv.EstablishSession(t.Context(), "prompt", nil)
	require.NoError(t, err)
	first.next(t, "open:")
	first.notify("done")
	require.Equal(t, "turn_stop", nextApidriverEvent(t, drv).Canonical)

	first.drop()

	apidriverHandshakeCalls(t, second)
	second.next(t, "enter:s1")
	second.notify("note")
	require.Equal(t, "notification", nextApidriverEvent(t, drv).Canonical)
	require.Equal(t, time.Second, <-slept)
}

func TestApidriverRedial_ExhaustedRetriesCloseEvents(t *testing.T) {
	first := newApidriverLink()
	slept := make(chan time.Duration, 4)
	drv := startDialedApidriver(t, reconnectApidriverDescriptor(), apidriverDialer(first, nil, nil), apidriverPolicy(2, slept))
	apidriverHandshakeCalls(t, first)

	first.drop()

	requireApidriverEventsClosed(t, drv)
	require.Len(t, slept, 2)
}

func TestApidriverRedial_CloseDuringRedialEndsTheDriver(t *testing.T) {
	first := newApidriverLink()
	redialing := make(chan struct{})
	blocking := &apidriverBlockingDial{queue: &apidriverDialQueue{links: []*apidriverLink{first}}, redialing: redialing}
	drv := startDialedApidriver(t, reconnectApidriverDescriptor(), blocking.dial, apidriverPolicy(3, make(chan time.Duration, 4)))
	apidriverHandshakeCalls(t, first)
	first.drop()
	<-redialing

	require.NoError(t, drv.Close())

	requireApidriverEventsClosed(t, drv)
}

func TestApidriverRedial_AFrameValueDoesNotOutliveTheConnection(t *testing.T) {
	first, second := newApidriverLink(), newApidriverLink()
	d := reconnectApidriverDescriptor()
	d.Runtime.API.Remember = []descriptor.FrameCapture{{In: descriptor.WireRef{"note"}, Capture: map[string]string{"fence": "gen"}}}
	d.Events["interrupt"] = descriptor.EventSpec{Out: descriptor.WireRef{"cancel"}, Send: map[string]any{"id": "{captured.fence}"}}
	drv := startDialedApidriver(t, d, apidriverDialer(first, second), apidriverPolicy(3, make(chan time.Duration, 4)))
	apidriverHandshakeCalls(t, first)
	_, err := drv.EstablishSession(t.Context(), "prompt", nil)
	require.NoError(t, err)
	first.next(t, "open:")
	first.in <- []byte(`{"method":"note","params":{"gen":"g3"}}`)
	require.Equal(t, "notification", nextApidriverEvent(t, drv).Canonical)

	first.drop()
	apidriverHandshakeCalls(t, second)
	second.next(t, "enter:s1")
	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))

	second.next(t, "cancel:")
}

const unmappedDescriptorYAML = `
id: neutral
runtime:
  transport: api
  api:
    protocol: jsonrpc2
    delivery: stdio
    format: ndjson
    serve: [x]
    handshake: { call: hello }
spawn:
  cmd: x
  interactive_required: true
events:
  session_start:
    in: thread/started
    map: { session_id: thread.id }
`

func serveApidriverUnmapped(
	peer *testutil.LinePeer,
	replies chan<- map[string]json.RawMessage,
) {
	var hello apidriverRequest
	if peer.ReadJSON(&hello) != nil {
		return
	}
	if peer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	note := map[string]any{"method": "unmapped/note", "params": map[string]string{}}
	ask := map[string]any{"id": 9, "method": "unmapped/ask", "params": map[string]string{}}
	if peer.WriteJSON(note) != nil || peer.WriteJSON(ask) != nil {
		return
	}
	var reply map[string]json.RawMessage
	if peer.ReadJSON(&reply) == nil {
		replies <- reply
	}
}

func TestApidriverUnmapped_AServerRequestIsRefusedAsMethodNotFound(t *testing.T) {
	in, out, peer := testutil.StdioPipe(t)
	replies := make(chan map[string]json.RawMessage, 1)
	go serveApidriverUnmapped(peer, replies)
	startApidriver(t, parseApidriverDescriptor(t, unmappedDescriptorYAML), jsonrpcconn.JSONRPCStdio{In: in, Out: out}, nil)

	select {
	case reply := <-replies:
		require.Equal(t, "9", string(reply["id"]), "the notification earned no reply")
		require.JSONEq(t, `{"code":-32601,"message":"method not found: unmapped/ask"}`, string(reply["error"]))
	case <-time.After(apidriverWait):
		t.Fatal("the unmapped request was never answered")
	}
}

func next(
	t *testing.T,
	c *httpclient.HTTPDriverClient,
) httpwire.HTTPDriverFrame {
	t.Helper()
	select {
	case f, ok := <-c.Frames():
		require.True(t, ok, "frames closed")
		return f
	case <-time.After(deadline):
		t.Fatal("no frame")
		return httpwire.HTTPDriverFrame{}
	}
}

const deadline = 5 * time.Second
