package jsonrpcconn_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/jsonrpcwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/jsonrpcconn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

type jsonrpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
}

func openStdioConn(t *testing.T) (
	conn *apiwire.Wire,
	linePeer *peer.LinePeer,
) {
	t.Helper()
	in, out, linePeer := peer.StdioPipe(t)
	conn = jsonrpcconn.New(connectref.Stdio{In: in, Out: out})
	t.Cleanup(func() { _ = conn.Close() })
	return conn, linePeer
}

func serveStdio(
	t *testing.T,
	script func(*peer.LinePeer),
) *apiwire.Wire {
	t.Helper()
	conn, linePeer := openStdioConn(t)
	go script(linePeer)
	return conn
}

func readJSONRPCRequest(linePeer *peer.LinePeer) (
	req jsonrpcRequest,
	err error,
) {
	msg, err := linePeer.Read()
	if err != nil {
		return jsonrpcRequest{}, err
	}
	return req, json.Unmarshal(msg, &req)
}

func mustReadJSONRPCRequest(
	t *testing.T,
	linePeer *peer.LinePeer,
) (req jsonrpcRequest) {
	t.Helper()
	req, err := readJSONRPCRequest(linePeer)
	require.NoError(t, err)
	return req
}

type fakeJSONRPCTransport struct {
	in      chan []byte
	out     chan []byte
	sendErr error
	done    chan struct{}
}

func newFakeJSONRPCTransport(t *testing.T) (fake *fakeJSONRPCTransport) {
	t.Helper()
	fake = &fakeJSONRPCTransport{
		in:   make(chan []byte, 8),
		out:  make(chan []byte, 8),
		done: make(chan struct{}),
	}
	t.Cleanup(func() { _ = fake.Close() })
	return fake
}

func (f *fakeJSONRPCTransport) Send(msg []byte) error {
	if f.sendErr != nil {
		return f.sendErr
	}
	f.out <- msg
	return nil
}

func (f *fakeJSONRPCTransport) Recv() (
	msg []byte,
	err error,
) {
	select {
	case received, ok := <-f.in:
		if !ok {
			return nil, io.EOF
		}
		return received, nil
	case <-f.done:
		return nil, io.EOF
	}
}

func (f *fakeJSONRPCTransport) Close() error {
	select {
	case <-f.done:
	default:
		close(f.done)
	}
	return nil
}

func overFakeTransport(
	t *testing.T,
	fake *fakeJSONRPCTransport,
) (conn *apiwire.Wire) {
	t.Helper()
	conn = jsonrpcconn.NewTransport(fake)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestJSONRPCConn_Call_RoundTrips(t *testing.T) {
	conn, linePeer := openStdioConn(t)
	answered := make(chan json.RawMessage, 1)
	go func() {
		result, err := conn.Call(t.Context(), "initialize", map[string]any{"clientInfo": map[string]string{"name": "crowbar"}})
		assert.NoError(t, err)
		answered <- result
	}()

	req := mustReadJSONRPCRequest(t, linePeer)
	require.Equal(t, "initialize", req.Method)
	require.NoError(t, linePeer.WriteJSON(map[string]any{"id": req.ID, "result": map[string]string{"home": "/fake"}}))

	require.JSONEq(t, `{"home":"/fake"}`, string(<-answered))
}

func TestJSONRPCConn_Call_WaitsInThePipeUntilALateChildAnswers(t *testing.T) {
	conn, linePeer := openStdioConn(t)
	answered := make(chan error, 1)
	go func() {
		_, err := conn.Call(context.Background(), "initialize", nil)
		answered <- err
	}()

	req := mustReadJSONRPCRequest(t, linePeer)
	select {
	case err := <-answered:
		t.Fatalf("the call returned before the child answered: %v", err)
	default:
	}
	require.NoError(t, linePeer.WriteJSON(map[string]any{"id": req.ID, "result": map[string]string{}}))
	require.NoError(t, <-answered)
}

func TestJSONRPCConn_Call_AChildThatHangsUpFailsTheCallAtOnce(t *testing.T) {
	conn := serveStdio(t, func(linePeer *peer.LinePeer) {
		_, _ = linePeer.Read()
		_ = linePeer.Close()
	})

	_, err := conn.Call(context.Background(), "initialize", nil)

	require.ErrorContains(t, err, "connection closed")
}

func TestJSONRPCConn_Call_ServerErrors(t *testing.T) {
	tests := []struct {
		name        string
		response    map[string]any
		wantCode    int
		contains    []string
		notContains []string
	}{
		{
			name:     "error surfaces as a typed Go error",
			response: map[string]any{"code": -32600, "message": "invalid request"},
			wantCode: -32600,
			contains: []string{"invalid request"},
		},
		{
			name: "data names the rejected fields and never echoes the rest",
			response: map[string]any{
				"code": 4001, "message": "invalid_params",
				"data": map[string]any{"reason": "missing", "fields": []string{"submission_id"}, "echo": "secret"},
			},
			wantCode:    4001,
			contains:    []string{"invalid_params (code 4001)", "missing", "submission_id"},
			notContains: []string{"secret"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertCallError(t, tc.response, tc.wantCode, tc.contains, tc.notContains)
		})
	}
}

func assertCallError(
	t *testing.T,
	response map[string]any,
	wantCode int,
	contains []string,
	notContains []string,
) {
	t.Helper()
	conn := serveReply(t, response)

	_, err := conn.Call(t.Context(), "thread/start", map[string]any{})

	var callErr *jsonrpcwire.CallError
	require.ErrorAs(t, err, &callErr)
	assert.Equal(t, wantCode, callErr.Code)
	for _, want := range contains {
		assert.Contains(t, err.Error(), want)
	}
	for _, unwanted := range notContains {
		assert.NotContains(t, err.Error(), unwanted)
	}
}

func TestJSONRPCConn_Frames_DeliversNotificationsAndAsksButNotOwnCallResponses(t *testing.T) {
	conn, linePeer := openStdioConn(t)
	require.NoError(t, linePeer.WriteJSON(map[string]any{"method": "thread/started", "params": map[string]string{"threadId": "t1"}}))
	require.NoError(t, linePeer.WriteJSON(map[string]any{
		"id": 99, "method": "item/permissions/requestApproval", "params": map[string]string{"tool": "shell"},
	}))

	notification := <-conn.Frames()
	require.Equal(t, "thread/started", notification.Method)
	require.Nil(t, notification.ID)
	ask := <-conn.Frames()
	require.Equal(t, "item/permissions/requestApproval", ask.Method)
	require.NotNil(t, ask.ID)

	require.NoError(t, conn.Reply(ask.ID, json.RawMessage(`{"decision":"approved"}`)))
	msg, err := linePeer.Read()
	require.NoError(t, err)
	var reply struct {
		ID     int             `json:"id"`
		Result json.RawMessage `json:"result"`
	}
	require.NoError(t, json.Unmarshal(msg, &reply))
	require.Equal(t, 99, reply.ID)
	require.JSONEq(t, `{"decision":"approved"}`, string(reply.Result))
}

func TestJSONRPCConn_Call_IsAnsweredWhileNotificationsBackUp(t *testing.T) {
	conn := serveStdio(t, func(linePeer *peer.LinePeer) {
		req, err := readJSONRPCRequest(linePeer)
		if !assert.NoError(t, err) {
			return
		}
		for i := 0; i < 500 && err == nil; i++ {
			err = linePeer.WriteJSON(map[string]any{"method": "item/agentMessage/delta", "params": map[string]int{"i": i}})
		}
		if !assert.NoError(t, err) {
			return
		}
		assert.NoError(t, linePeer.WriteJSON(map[string]any{"id": req.ID, "result": map[string]string{}}))
	})

	_, err := conn.Call(t.Context(), "turn/interrupt", map[string]any{})
	require.NoError(t, err, "the response must not queue behind undelivered notifications")

	first := <-conn.Frames()
	require.Equal(t, "item/agentMessage/delta", first.Method, "nothing read is lost")
	require.False(t, conn.Overflowed())
}

func TestJSONRPCConn_Notify_SendsNoID(t *testing.T) {
	conn, linePeer := openStdioConn(t)

	require.NoError(t, conn.Notify("turn/interrupt", map[string]string{"threadId": "t1"}))

	msg, err := linePeer.Read()
	require.NoError(t, err)
	var frame map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(msg, &frame))
	_, hasID := frame["id"]
	require.False(t, hasID, "a notification must carry no id")
	require.JSONEq(t, `"turn/interrupt"`, string(frame["method"]))
}

func TestJSONRPCConn_UnmarshalableParamsFailBeforeAnyWrite(t *testing.T) {
	conn, linePeer := openStdioConn(t)

	_, err := conn.Call(t.Context(), "initialize", map[string]any{"bad": make(chan int)})
	require.ErrorContains(t, err, "marshal params")
	require.ErrorContains(t, conn.Notify("progress", map[string]any{"bad": make(chan int)}), "marshal params")

	require.NoError(t, conn.Notify("progress", nil))
	assert.Equal(t, "progress", mustReadJSONRPCRequest(t, linePeer).Method)
}

func TestJSONRPCConn_Call_AfterCloseReturnsConnectionClosedWithoutBlocking(t *testing.T) {
	conn, _ := openStdioConn(t)
	require.NoError(t, conn.Close())

	_, err := conn.Call(t.Context(), "initialize", nil)

	require.ErrorContains(t, err, "connection closed")
}

func TestJSONRPCConn_Close_UnblocksAPendingCallAndEndsFrames(t *testing.T) {
	conn, linePeer := openStdioConn(t)
	done := make(chan error, 1)
	go func() {
		_, err := conn.Call(context.Background(), "thread/start", map[string]any{})
		done <- err
	}()
	mustReadJSONRPCRequest(t, linePeer)

	require.NoError(t, conn.Close())

	require.Error(t, <-done)
	_, open := <-conn.Frames()
	require.False(t, open)
}

func TestJSONRPCConn_Call_ContextCanceledUnblocksWithContextError(t *testing.T) {
	conn, linePeer := openStdioConn(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := conn.Call(ctx, "initialize", nil)
		done <- err
	}()
	mustReadJSONRPCRequest(t, linePeer)

	cancel()

	require.ErrorIs(t, <-done, context.Canceled)
}

func TestJSONRPCConn_MalformedLineIsDroppedNotFatal(t *testing.T) {
	conn, linePeer := openStdioConn(t)
	require.NoError(t, linePeer.Write([]byte("not json at all")))
	require.NoError(t, linePeer.WriteJSON(map[string]any{"method": "progress", "params": map[string]string{"ok": "yes"}}))

	assert.Equal(t, "progress", (<-conn.Frames()).Method)
}

func TestJSONRPCConn_NonNumericResponseIDIsDroppedNotFatal(t *testing.T) {
	conn := serveStdio(t, func(linePeer *peer.LinePeer) {
		req, err := readJSONRPCRequest(linePeer)
		if !assert.NoError(t, err) {
			return
		}
		assert.NoError(t, linePeer.WriteJSON(map[string]any{"id": "not-a-number", "result": map[string]string{}}))
		assert.NoError(t, linePeer.WriteJSON(map[string]any{"id": req.ID, "result": map[string]string{"ok": "yes"}}))
	})

	result, err := conn.Call(t.Context(), "initialize", nil)

	require.NoError(t, err)
	require.JSONEq(t, `{"ok":"yes"}`, string(result))
}

func TestJSONRPCConn_ReplyError_AnswersAnAskWithAnErrorResponse(t *testing.T) {
	conn, linePeer := openStdioConn(t)
	require.NoError(t, linePeer.WriteJSON(map[string]any{"id": 41, "method": "unknown/ask", "params": map[string]string{}}))
	ask := <-conn.Frames()

	require.NoError(t, conn.ReplyError(ask.ID, -32601, "method not found"))

	msg, err := linePeer.Read()
	require.NoError(t, err)
	var reply struct {
		ID    int `json:"id"`
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Result json.RawMessage `json:"result"`
	}
	require.NoError(t, json.Unmarshal(msg, &reply))
	require.Equal(t, 41, reply.ID)
	require.Equal(t, -32601, reply.Error.Code)
	require.Equal(t, "method not found", reply.Error.Message)
	require.Empty(t, reply.Result, "an error response carries no result")
}

func TestJSONRPCConn_OverTransport_CallRoundTripsFramesWithEmbeddedNewlines(t *testing.T) {
	fake := newFakeJSONRPCTransport(t)
	conn := overFakeTransport(t, fake)
	answered := make(chan json.RawMessage, 1)
	go func() {
		result, err := conn.Call(t.Context(), "echo", map[string]string{"s": "a\nb"})
		assert.NoError(t, err)
		answered <- result
	}()

	var req struct {
		ID     json.RawMessage   `json:"id"`
		Params map[string]string `json:"params"`
	}
	require.NoError(t, json.Unmarshal(<-fake.out, &req))
	require.Equal(t, "a\nb", req.Params["s"])
	fake.in <- []byte(`{"id":` + string(req.ID) + ",\n" + `"result":"x\ny"}`)

	require.JSONEq(t, `"x\ny"`, string(<-answered))
}

func TestJSONRPCConn_OverTransport_NotifySendsOneUnframedMessage(t *testing.T) {
	fake := newFakeJSONRPCTransport(t)
	conn := overFakeTransport(t, fake)

	require.NoError(t, conn.Notify("progress", nil))

	msg := <-fake.out
	require.NotEqual(t, byte('\n'), msg[len(msg)-1], "the transport owns framing")
	require.JSONEq(t, `{"jsonrpc":"2.0","method":"progress","params":null}`, string(msg))
}

func TestJSONRPCConn_OverTransport_ServerRequestIsRepliedTo(t *testing.T) {
	fake := newFakeJSONRPCTransport(t)
	conn := overFakeTransport(t, fake)
	fake.in <- []byte(`{"id":7,"method":"ask","params":{}}`)

	frame := <-conn.Frames()
	require.Equal(t, "ask", frame.Method)
	require.NoError(t, conn.Reply(frame.ID, json.RawMessage(`{"ok":true}`)))

	require.JSONEq(t, `{"jsonrpc":"2.0","id":7,"result":{"ok":true}}`, string(<-fake.out))
}

func TestJSONRPCConn_OverTransport_RecvErrorEndsPendingCallsAndFrames(t *testing.T) {
	fake := newFakeJSONRPCTransport(t)
	conn := overFakeTransport(t, fake)
	done := make(chan error, 1)
	go func() {
		_, err := conn.Call(t.Context(), "slow", nil)
		done <- err
	}()
	<-fake.out

	close(fake.in)

	require.ErrorContains(t, <-done, "connection closed")
	_, open := <-conn.Frames()
	require.False(t, open)
}

func TestJSONRPCConn_OverTransport_SendFailureFailsTheCall(t *testing.T) {
	fake := newFakeJSONRPCTransport(t)
	fake.sendErr = errors.New("socket gone")
	conn := overFakeTransport(t, fake)

	_, err := conn.Call(t.Context(), "initialize", nil)

	require.ErrorContains(t, err, "socket gone")
}

func serveReply(
	t *testing.T,
	errorBody map[string]any,
) *apiwire.Wire {
	t.Helper()
	return serveStdio(t, func(linePeer *peer.LinePeer) {
		req, err := readJSONRPCRequest(linePeer)
		if !assert.NoError(t, err) {
			return
		}
		assert.NoError(t, linePeer.WriteJSON(map[string]any{"id": req.ID, "error": errorBody}))
	})
}

func TestJSONRPCCallError_DetailIsTruncatedToTwoHundredRunes(t *testing.T) {
	conn := serveReply(t, map[string]any{
		"code": 1, "message": "bad",
		"data": map[string]any{"reason": strings.Repeat("é", 300)},
	})

	_, err := conn.Call(t.Context(), "m", nil)

	var callErr *jsonrpcwire.CallError
	require.ErrorAs(t, err, &callErr)
	require.Equal(t, strings.Repeat("é", 200)+"…", callErr.Detail)
}

func TestJSONRPCCallError_UnreadableDataYieldsNoDetail(t *testing.T) {
	conn := serveReply(t, map[string]any{"code": 1, "message": "bad", "data": "plain string"})

	_, err := conn.Call(t.Context(), "m", nil)

	var callErr *jsonrpcwire.CallError
	require.ErrorAs(t, err, &callErr)
	require.Empty(t, callErr.Detail)
}
