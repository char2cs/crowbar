package apiclient_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apidriver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/jsonrpcwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

type apidriverSendFailureCase struct {
	name      string
	canonical string
	script    []apidriverScriptedCall
	want      string
}

func TestApidriverSend_MergesValuesRememberedFromEarlierCaptures(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "thread/start", result: `{"thread":{"id":"t-9"}}`},
		{method: "turn/start", result: `{"turn":{"id":"turn-1"}}`},
		{method: "turn/interrupt", result: `{}`},
	})
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)
	_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": "", "cwd": apidriverCwd, "text": "hi"})
	require.NoError(t, err)

	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))

	require.Contains(t, (*seen)[2], `"threadId":"t-9"`)
	require.Contains(t, (*seen)[2], `"turnId":"turn-1"`)
}

func assertApidriverSendFailure(
	t *testing.T,
	tc apidriverSendFailureCase,
) {
	t.Helper()
	stdio, _ := scriptedApidriverServer(t, tc.script)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	err := drv.Send(t.Context(), tc.canonical, nil)

	require.ErrorContains(t, err, tc.want)
}

func TestApidriverSend_Failures(t *testing.T) {
	tests := []apidriverSendFailureCase{
		{
			name:      "a JSON-RPC error from the reply is propagated",
			canonical: "interrupt",
			script:    []apidriverScriptedCall{{method: "turn/interrupt", errCode: -32600, errMessage: "missing field `turnId`"}},
			want:      "missing field",
		},
		{name: "an undeclared outbound event is refused", canonical: "no-such-event", want: "does not declare outbound event"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverSendFailure(t, tc) })
	}
}

const (
	apidriverWait   = 5 * time.Second
	turnCompletedFx = `{"method":"turn/completed","params":{"threadId":"th-1","turn":{"id":"tn-1","items":[],"status":"completed"}}}`
	itemStartedFx   = `{"method":"item/started","params":{"item":{"type":"userMessage","id":"i-1","content":[{"type":"text","text":"hi"}]},"threadId":"th-1","turnId":"tn-1"}}`
)

const declaredHandshakeYAML = `
id: declared
runtime:
  transport: api
  api:
    protocol: jsonrpc2
    delivery: stdio
    format: ndjson
    serve: [x]
    handshake: { call: hello, params: { client: { name: probe } }, notify: ready }
spawn:
  cmd: x
  interactive_required: true
events:
  session_start:
    in: thread/started
    map: { session_id: thread.id }
`

type apidriverScriptedCall struct {
	method     string
	result     string
	errCode    int
	errMessage string
}

type apidriverRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func loadApidriverCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}

func loadApidriverHermes(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "hermes", nil)
	require.NoError(t, err)
	return d
}

func parseApidriverDescriptor(
	t *testing.T,
	raw string,
) *descriptor.Descriptor {
	t.Helper()
	d, failures := descriptor.New(t.TempDir()).Validate([]byte(raw))
	require.Empty(t, failures)
	require.NotNil(t, d)
	return d
}

func serveApidriverHandshake(
	linePeer *peer.LinePeer,
	afterInit func(linePeer *peer.LinePeer),
) {
	var hello apidriverRequest
	if linePeer.ReadJSON(&hello) != nil {
		return
	}
	if linePeer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	if _, err := linePeer.Read(); err != nil {
		return
	}
	afterInit(linePeer)
}

func fakeApidriverServer(
	t *testing.T,
	afterInit func(linePeer *peer.LinePeer),
) connectref.Stdio {
	t.Helper()
	in, out, linePeer := peer.StdioPipe(t)
	go serveApidriverHandshake(linePeer, afterInit)
	return connectref.Stdio{In: in, Out: out}
}

func scriptedApidriverReply(
	id json.RawMessage,
	step apidriverScriptedCall,
) map[string]any {
	if step.errCode == 0 {
		return map[string]any{"id": id, "result": json.RawMessage(step.result)}
	}
	return map[string]any{"id": id, "error": map[string]any{"code": step.errCode, "message": step.errMessage}}
}

func serveApidriverScript(
	t *testing.T,
	linePeer *peer.LinePeer,
	script []apidriverScriptedCall,
	seen *[]string,
) {
	t.Helper()
	for _, step := range script {
		var req apidriverRequest
		if linePeer.ReadJSON(&req) != nil {
			return
		}
		assert.Equal(t, step.method, req.Method, "unexpected call")
		*seen = append(*seen, string(req.Params))
		if linePeer.WriteJSON(scriptedApidriverReply(req.ID, step)) != nil {
			return
		}
	}
	_, _ = linePeer.Read()
}

func scriptedApidriverServer(
	t *testing.T,
	script []apidriverScriptedCall,
) (
	stdio connectref.Stdio,
	seen *[]string,
) {
	t.Helper()
	seen = &[]string{}
	stdio = fakeApidriverServer(t, func(linePeer *peer.LinePeer) {
		serveApidriverScript(t, linePeer, script, seen)
	})
	return stdio, seen
}

func startApidriver(
	t *testing.T,
	d *descriptor.Descriptor,
	stdio connectref.Stdio,
	origin apiwire.Origin,
) apidriver.Conn {
	t.Helper()
	drv, err := apiclient.Start(t.Context(), d, stdio, origin)
	require.NoError(t, err)
	t.Cleanup(func() { _ = drv.Close() })
	return drv
}

func nextApidriverEvent(
	t *testing.T,
	drv apidriver.Conn,
) apiframe.Event {
	t.Helper()
	select {
	case ev, ok := <-drv.Events():
		require.True(t, ok, "events closed")
		return ev
	case <-time.After(apidriverWait):
		t.Fatal("timed out waiting for an event")
		return apiframe.Event{}
	}
}

func requireApidriverEventsClosed(
	t *testing.T,
	drv apidriver.Conn,
) {
	t.Helper()
	select {
	case _, ok := <-drv.Events():
		require.False(t, ok)
	case <-time.After(apidriverWait):
		t.Fatal("events never closed")
	}
}

func serveApidriverHello(
	linePeer *peer.LinePeer,
	seen chan<- apidriverRequest,
) {
	var call, note apidriverRequest
	if linePeer.ReadJSON(&call) != nil {
		return
	}
	if linePeer.WriteJSON(map[string]any{"id": call.ID, "result": map[string]string{}}) != nil {
		return
	}
	seen <- call
	if linePeer.ReadJSON(&note) == nil {
		seen <- note
	}
}

func TestStartApidriver_SpeaksTheHandshakeItsDescriptorDeclares(t *testing.T) {
	in, out, linePeer := peer.StdioPipe(t)
	seen := make(chan apidriverRequest, 2)
	go serveApidriverHello(linePeer, seen)

	startApidriver(t, parseApidriverDescriptor(t, declaredHandshakeYAML), connectref.Stdio{In: in, Out: out}, nil)

	call, note := <-seen, <-seen
	assert.Equal(t, "hello", call.Method)
	assert.JSONEq(t, `{"client":{"name":"probe"}}`, string(call.Params))
	assert.Equal(t, "ready", note.Method)
	assert.Empty(t, note.ID, "the follow-up is a notification")
}

func TestStartApidriver_MissingHandshakeCallIsAnErrorThatClosesTheStdio(t *testing.T) {
	d := &descriptor.Descriptor{ID: "no-handshake"}
	in, out, _ := peer.StdioPipe(t)

	_, err := apiclient.Start(t.Context(), d, connectref.Stdio{In: in, Out: out}, nil)

	require.Error(t, err)
	_, err = in.Write([]byte("{}\n"))
	require.ErrorIs(t, err, os.ErrClosed, "a refused start closes the stdio it was handed")
}

func TestStartApidriver_StdioDropClosesEvents(t *testing.T) {
	stdio := fakeApidriverServer(t, func(linePeer *peer.LinePeer) { _ = linePeer.Close() })
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	requireApidriverEventsClosed(t, drv)
}

func refuseApidriverDial(context.Context) (
	jsonrpcwire.Transport,
	error,
) {
	return nil, context.Canceled
}

func TestStartApidriverDial_ADialFailureNamesTheProvider(t *testing.T) {
	_, err := apiclient.StartDial(t.Context(), reconnectApidriverDescriptor(), refuseApidriverDial, apiwire.Reconnect{}, nil)

	require.ErrorContains(t, err, "fake dial")
}

func TestApidriverWire_AHealthyConnectionDoesNotOverflow(t *testing.T) {
	stdio, _ := scriptedApidriverServer(t, nil)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	assert.False(t, drv.Overflowed())
}

func TestApidriverWire_CloseClosesTheUnderlyingConnectionAndTheEvents(t *testing.T) {
	in, out, linePeer := peer.StdioPipe(t)
	go serveApidriverHandshake(linePeer, func(*peer.LinePeer) {})
	drv := startApidriver(t, loadApidriverCodex(t), connectref.Stdio{In: in, Out: out}, nil)

	require.NoError(t, drv.Close())

	requireApidriverEventsClosed(t, drv)
	_, err := in.Write([]byte("{}\n"))
	require.ErrorIs(t, err, os.ErrClosed)
}
