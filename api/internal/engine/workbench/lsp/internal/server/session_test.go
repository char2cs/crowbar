package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/transport"
)

var errBoom = errors.New("boom")

type fakeServer struct {
	conn   net.Conn
	reader *bufio.Reader

	mu       sync.Mutex
	requests []protocol.Request
	notifs   []protocol.Notification

	gotReq   chan protocol.Request
	gotNotif chan protocol.Notification
	gotReply chan []byte
}

func newFakeServer(
	conn net.Conn,
) (
	f *fakeServer,
) {
	f = &fakeServer{
		conn:     conn,
		reader:   bufio.NewReader(conn),
		gotReq:   make(chan protocol.Request, 16),
		gotNotif: make(chan protocol.Notification, 16),
		gotReply: make(chan []byte, 16),
	}
	go f.readLoop()
	return f
}

func (f *fakeServer) readLoop() {
	for {
		payload, err := protocol.ReadMessage(f.reader)
		if err != nil {
			return
		}
		f.handle(payload)
	}
}

func (f *fakeServer) handle(
	payload []byte,
) {
	var probe struct {
		ID     *int            `json:"id"`
		Result json.RawMessage `json:"result"`
		Error  json.RawMessage `json:"error"`
	}
	_ = json.Unmarshal(payload, &probe)
	if probe.Result != nil || probe.Error != nil {
		f.gotReply <- payload
		return
	}

	if probe.ID == nil {
		var n protocol.Notification
		_ = json.Unmarshal(payload, &n)
		f.mu.Lock()
		f.notifs = append(f.notifs, n)
		f.mu.Unlock()
		f.gotNotif <- n
		return
	}

	var r protocol.Request
	_ = json.Unmarshal(payload, &r)
	f.mu.Lock()
	f.requests = append(f.requests, r)
	f.mu.Unlock()
	f.gotReq <- r
}

func (f *fakeServer) respond(
	id int,
	result any,
) {
	raw, _ := json.Marshal(result)
	resp := protocol.Response{
		JSONRPC: jsonRPCVersion,
		ID:      &id,
		Result:  raw,
	}
	out, _ := json.Marshal(resp)
	_ = protocol.WriteMessage(f.conn, out)
}

func (f *fakeServer) pushDiagnostics(
	uri string,
	diags []map[string]any,
) {
	params, _ := json.Marshal(map[string]any{
		"uri":         uri,
		"diagnostics": diags,
	})
	resp := protocol.Response{
		JSONRPC: jsonRPCVersion,
		Method:  "textDocument/publishDiagnostics",
		Params:  params,
	}
	out, _ := json.Marshal(resp)
	_ = protocol.WriteMessage(f.conn, out)
}

func (f *fakeServer) notifCount(
	method string,
) (
	count int,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, notif := range f.notifs {
		if notif.Method == method {
			count++
		}
	}
	return count
}

func newOverTransport(
	transport io.ReadWriteCloser,
	spawn transport.Spawn,
) *Session {
	s := newSession(nil)
	s.spawn = spawn
	s.swapTransport(transport)
	return s
}

func newTestServer(
	t *testing.T,
) (
	*Session,
	*fakeServer,
) {
	t.Helper()
	clientConn, serverConn := net.Pipe()
	fake := newFakeServer(serverConn)

	srv := newOverTransport(clientConn, nil)
	t.Cleanup(func() { _ = srv.Close() })
	return srv, fake
}

func TestServer_InitializeHandshake(t *testing.T) {
	srv, fake := newTestServer(t)

	done := make(chan error, 1)
	go func() {
		done <- srv.Initialize(context.Background(), "/tmp/proj")
	}()

	req := <-fake.gotReq
	assert.Equal(t, "initialize", req.Method)

	var params map[string]any
	require.NoError(t, json.Unmarshal(req.Params, &params))
	assert.Equal(t, "file:///tmp/proj", params["rootUri"])

	fake.respond(req.ID, map[string]any{"capabilities": map[string]any{}})

	notif := <-fake.gotNotif
	assert.Equal(t, "initialized", notif.Method)

	require.NoError(t, <-done)
}

func TestServer_RequestCorrelatesResult(t *testing.T) {
	srv, fake := newTestServer(t)

	type result struct {
		raw json.RawMessage
		err error
	}
	done := make(chan result, 1)
	go func() {
		raw, err := srv.Request(context.Background(), "textDocument/hover", map[string]any{"x": 1})
		done <- result{raw, err}
	}()

	req := <-fake.gotReq
	assert.Equal(t, "textDocument/hover", req.Method)
	fake.respond(req.ID, map[string]any{"contents": "doc"})

	got := <-done
	require.NoError(t, got.err)
	assert.JSONEq(t, `{"contents":"doc"}`, string(got.raw))
}

func TestServer_RequestReturnsRPCError(t *testing.T) {
	srv, fake := newTestServer(t)

	done := make(chan error, 1)
	go func() {
		_, err := srv.Request(context.Background(), "bad", nil)
		done <- err
	}()

	req := <-fake.gotReq
	id := req.ID
	resp := protocol.Response{
		JSONRPC: jsonRPCVersion,
		ID:      &id,
		Error:   &protocol.RPCError{Code: -32601, Message: "method not found"},
	}
	out, _ := json.Marshal(resp)
	require.NoError(t, protocol.WriteMessage(fake.conn, out))

	err := <-done
	require.Error(t, err)
	assert.Contains(t, err.Error(), "method not found")
}

func TestServer_CloseThenRequestErrors(t *testing.T) {
	srv, _ := newTestServer(t)

	require.NoError(t, srv.Close())

	_, err := srv.Request(context.Background(), "textDocument/hover", nil)
	require.Error(t, err)
}

func TestServer_RequestRespectsContextCancel(t *testing.T) {
	srv, fake := newTestServer(t)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := srv.Request(ctx, "textDocument/hover", nil)
		done <- err
	}()

	<-fake.gotReq
	cancel()

	err := <-done
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestServer_NotifyAfterCloseErrors(t *testing.T) {
	srv, _ := newTestServer(t)
	require.NoError(t, srv.Close())

	err := srv.Notify(context.Background(), "textDocument/didClose", nil)
	require.Error(t, err)
}

func TestServer_RequestRejectsUnmarshalableParams(t *testing.T) {
	srv, _ := newTestServer(t)
	_, err := srv.Request(context.Background(), "x", make(chan int))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "marshal")
}

func TestServer_NotifyRejectsUnmarshalableParams(t *testing.T) {
	srv, _ := newTestServer(t)
	err := srv.Notify(context.Background(), "x", make(chan int))
	require.Error(t, err)
}

func TestServer_NotifyRespectsContextCancel(t *testing.T) {
	srv, _ := newTestServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := srv.Notify(ctx, "x", nil)
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestServer_CloseIsIdempotent(t *testing.T) {
	srv, _ := newTestServer(t)
	require.NoError(t, srv.Close())
	require.NoError(t, srv.Close())
}

type errTransport struct {
	writeErr error
	closed   chan struct{}
	once     sync.Once
}

func newErrTransport(
	writeErr error,
) *errTransport {
	return &errTransport{writeErr: writeErr, closed: make(chan struct{})}
}

func (e *errTransport) Read(
	_ []byte,
) (
	int,
	error,
) {
	<-e.closed
	return 0, io.EOF
}

func (e *errTransport) Write(
	_ []byte,
) (
	int,
	error,
) {
	return 0, e.writeErr
}

func (e *errTransport) Close() error {
	e.once.Do(func() { close(e.closed) })
	return nil
}

func TestServer_WritePropagatesTransportError(t *testing.T) {
	srv := newOverTransport(newErrTransport(errBoom), nil)
	t.Cleanup(func() { _ = srv.Close() })

	err := srv.Notify(context.Background(), "x", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "write")
}

func TestServer_PendingRequestFailsOnClose(t *testing.T) {
	srv, fake := newTestServer(t)

	done := make(chan error, 1)
	go func() {
		_, err := srv.Request(context.Background(), "slow", nil)
		done <- err
	}()
	<-fake.gotReq

	require.NoError(t, srv.Close())

	err := <-done
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrClosed)
}

func TestServer_InitializeDeclaresEditorCapabilities(t *testing.T) {
	srv, fake := newTestServer(t)

	go func() { _ = srv.Initialize(context.Background(), "/repo") }()
	req := <-fake.gotReq

	var params struct {
		Capabilities struct {
			TextDocument map[string]json.RawMessage `json:"textDocument"`
		} `json:"capabilities"`
	}
	require.NoError(t, json.Unmarshal(req.Params, &params))
	for _, feature := range []string{
		"hover", "completion", "signatureHelp", "documentSymbol", "codeAction", "codeLens",
		"formatting", "rename", "references", "definition", "semanticTokens",
	} {
		assert.Contains(t, params.Capabilities.TextDocument, feature)
	}
	assert.Contains(t,
		string(params.Capabilities.TextDocument["codeAction"]), "codeActionLiteralSupport")
	fake.respond(req.ID, map[string]any{})
}

func TestServer_HandshakeWithAnOddExecuteCommandProviderStartsWithNoCommands(t *testing.T) {
	srv, fake := newTestServer(t)

	done := make(chan error, 1)
	go func() { done <- srv.Initialize(context.Background(), "/repo") }()
	req := <-fake.gotReq
	fake.respond(req.ID, map[string]any{"capabilities": map[string]any{
		"semanticTokensProvider": map[string]any{
			"legend": map[string]any{"tokenTypes": []string{"type"}, "tokenModifiers": []string{}},
			"full":   true,
		},
		"executeCommandProvider": map[string]any{"commands": "gopls.tidy"},
	}})

	require.NoError(t, <-done)
	assert.False(t, srv.CanExecute("gopls.tidy"))
	assert.True(t, srv.SemanticTokens().Full())
}

func TestServer_HandshakeRejectsAnUndecodableResult(t *testing.T) {
	srv, fake := newTestServer(t)

	done := make(chan error, 1)
	go func() { done <- srv.Initialize(context.Background(), "/repo") }()
	req := <-fake.gotReq
	fake.respond(req.ID, "not an object")

	require.ErrorContains(t, <-done, "initialize result")
}

func TestServer_HandshakeRecordsServerFeaturesAndSendsInitOptions(t *testing.T) {
	srv, fake := newTestServer(t)
	srv.initOptions = map[string]any{"semanticTokens": true}

	done := make(chan error, 1)
	go func() { done <- srv.Initialize(context.Background(), "/repo") }()
	req := <-fake.gotReq
	assert.Contains(t, string(req.Params), `"initializationOptions":{"semanticTokens":true}`)

	fake.respond(req.ID, map[string]any{"capabilities": map[string]any{
		"semanticTokensProvider": map[string]any{
			"legend": map[string]any{"tokenTypes": []string{"type"}, "tokenModifiers": []string{}},
			"full":   map[string]any{"delta": true},
		},
		"executeCommandProvider": map[string]any{"commands": []string{"gopls.tidy"}},
	}})
	<-fake.gotNotif
	require.NoError(t, <-done)

	support := srv.SemanticTokens()
	assert.True(t, support.Full())
	assert.True(t, support.Delta())
	assert.False(t, support.Range())
	assert.True(t, srv.CanExecute("gopls.tidy"))
	assert.False(t, srv.CanExecute("editor.action.showReferences"))
}
