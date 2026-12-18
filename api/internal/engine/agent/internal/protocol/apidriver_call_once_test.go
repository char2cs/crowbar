package protocol_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

func TestCallApidriverOnce_HandshakesMakesTheOneCallAndHangsUp(t *testing.T) {
	l := newApidriverLink()

	raw, err := protocol.CallApidriverOnce(t.Context(), reconnectApidriverDescriptor(), apidriverDialer(l), "open", map[string]any{})

	require.NoError(t, err)
	require.JSONEq(t, `{"id":"s1"}`, string(raw))
	for _, want := range []string{"hello:", "ready:", "open:"} {
		l.next(t, want)
	}
	select {
	case <-l.done:
	case <-time.After(apidriverWait):
		t.Fatal("the one-off connection was left open")
	}
}

func TestCallApidriverOnce_ADialFailureNamesTheProvider(t *testing.T) {
	_, err := protocol.CallApidriverOnce(t.Context(), reconnectApidriverDescriptor(), apidriverDialer(nil), "open", nil)

	require.ErrorContains(t, err, "fake dial")
}

func newApidriverLink() (l *apidriverLink) {
	l = &apidriverLink{
		in: make(chan []byte, 8), out: make(chan []byte, 8),
		done: make(chan struct{}), calls: make(chan string, 16),
	}
	go l.serve()
	return l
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

func apidriverDialer(links ...*apidriverLink) apiwire.ApidriverDial {
	queue := &apidriverDialQueue{links: links}
	return queue.dial
}

const (
	apidriverWait   = 5 * time.Second
	turnCompletedFx = `{"method":"turn/completed","params":{"threadId":"th-1","turn":{"id":"tn-1","items":[],"status":"completed"}}}`
	itemStartedFx   = `{"method":"item/started","params":{"item":{"type":"userMessage","id":"i-1","content":[{"type":"text","text":"hi"}]},"threadId":"th-1","turnId":"tn-1"}}`
)

type apidriverLink struct {
	in    chan []byte
	out   chan []byte
	done  chan struct{}
	once  sync.Once
	calls chan string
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
