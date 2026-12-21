package protocol_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/httpwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/jsonrpcwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpclient"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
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

func apidriverDialer(links ...*apidriverLink) apiwire.Dial {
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
	jsonrpcwire.Transport,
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
	c *httpclient.Client,
) httpwire.Frame {
	t.Helper()
	select {
	case f, ok := <-c.Frames():
		require.True(t, ok, "frames closed")
		return f
	case <-time.After(deadline):
		t.Fatal("no frame")
		return httpwire.Frame{}
	}
}

const deadline = 5 * time.Second

func TestStartAPIDriver_PropagatesTheUnderlyingStartFailure(t *testing.T) {
	in, out, linePeer := peer.StdioPipe(t)
	require.NoError(t, linePeer.Close())

	conn, err := protocol.StartAPIDriver(t.Context(), loadApidriverCodex(t), connectref.Stdio{In: in, Out: out}, nil)

	require.Error(t, err)
	assert.Nil(t, conn.Control)
}

func TestStartAPIDriver_HandsBackAConnOverTheStdioPeer(t *testing.T) {
	in, out, linePeer := peer.StdioPipe(t)
	go answerEveryCall(linePeer)

	conn, err := protocol.StartAPIDriver(t.Context(), loadApidriverCodex(t), connectref.Stdio{In: in, Out: out}, nil)

	require.NoError(t, err)
	assert.NotNil(t, conn.Events())
	assert.NoError(t, conn.Close())
}

func TestStartServe_PipesTheChildStdioThroughTheReturnedHandles(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "cat")
	stdio, err := protocol.StartServe(cmd)
	require.NoError(t, err)

	_, err = stdio.In.Write([]byte("ping\n"))
	require.NoError(t, err)
	buf := make([]byte, len("ping\n"))
	_, err = stdio.Out.Read(buf)

	require.NoError(t, err)
	assert.Equal(t, "ping\n", string(buf))
	require.NoError(t, stdio.In.Close())
	require.NoError(t, cmd.Wait())
	assert.NoError(t, stdio.Out.Close())
}

func TestStartServe_ACommandThatCannotStartIsAnError(t *testing.T) {
	_, err := protocol.StartServe(exec.CommandContext(t.Context(), "/nonexistent/crowbar-serve"))

	require.ErrorContains(t, err, "protocol: start serve")
}

func answerEveryCall(linePeer *peer.LinePeer) {
	for {
		var req struct {
			ID json.RawMessage `json:"id"`
		}
		if linePeer.ReadJSON(&req) != nil {
			return
		}
		if len(req.ID) == 0 {
			continue
		}
		if linePeer.WriteJSON(map[string]any{"id": req.ID, "result": map[string]any{}}) != nil {
			return
		}
	}
}

type connScriptedCall struct {
	method string
	result string
}

type connRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func connScriptedServer(
	t *testing.T,
	script []connScriptedCall,
) (
	stdio connectref.Stdio,
	seenParams *[]string,
) {
	t.Helper()
	seen := make([]string, 0, len(script))
	in, out, linePeer := peer.StdioPipe(t)
	go connServe(t, linePeer, script, &seen)
	return connectref.Stdio{In: in, Out: out}, &seen
}

func connServe(
	t *testing.T,
	linePeer *peer.LinePeer,
	script []connScriptedCall,
	seen *[]string,
) {
	t.Helper()
	for i := -2; i < len(script); i++ {
		var req connRequest
		if linePeer.ReadJSON(&req) != nil {
			return
		}
		if i == -1 {
			continue
		}
		result := json.RawMessage(`{}`)
		if i >= 0 {
			assert.Equal(t, script[i].method, req.Method, "unexpected call reaching the wire")
			*seen = append(*seen, string(req.Params))
			result = json.RawMessage(script[i].result)
		}
		assert.NoError(t, linePeer.WriteJSON(map[string]any{"id": req.ID, "result": result}))
	}
}

func TestConn_ForwardsEveryCallThroughToTheUnderlyingDriver(t *testing.T) {
	stdio, seen := connScriptedServer(t, []connScriptedCall{
		{method: "thread/resume", result: `{"thread":{"id":"sid-1"}}`},
		{method: "thread/inject_items", result: `{}`},
		{method: "turn/start", result: `{"turn":{"id":"turn-1"}}`},
	})
	conn, err := protocol.StartAPIDriver(t.Context(), loadApidriverCodex(t), stdio, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	out, err := conn.EstablishSession(t.Context(), "prompt", map[string]string{"session_id": "sid-1", "cwd": "/work"})
	require.NoError(t, err)
	assert.Equal(t, "sid-1", out["session_id"])

	err = conn.InjectAt(t.Context(), "context", map[string]string{
		"session_id": "sid-1", "context": "while you were away, this happened",
	})
	require.NoError(t, err)
	require.Len(t, *seen, 2)
	assert.Contains(t, (*seen)[1], `"threadId":"sid-1"`)
	assert.Contains(t, (*seen)[1], "while you were away, this happened")

	out, err = conn.Dispatch(t.Context(), "prompt", map[string]string{"session_id": "sid-1", "cwd": "/work", "text": "hi"})
	require.NoError(t, err)
	assert.Equal(t, "sid-1", out["session_id"])
	assert.Len(t, *seen, 3)
	assert.False(t, conn.Overflowed())
}

func TestConn_InjectAtAnUndeclaredMomentNeverReachesTheWire(t *testing.T) {
	stdio, seen := connScriptedServer(t, nil)
	conn, err := protocol.StartAPIDriver(t.Context(), loadApidriverCodex(t), stdio, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	err = conn.InjectAt(t.Context(), "resume", map[string]string{"session_id": "sid-1"})

	require.NoError(t, err)
	assert.Empty(t, *seen)
}

func loadApidriverCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}
