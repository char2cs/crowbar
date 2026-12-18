package wsconn_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/wsconn"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func freshTickets(fake *testutil.FakeWS) func(context.Context) (connectref.ConnectEndpoint, error) {
	return func(context.Context) (
		connectref.ConnectEndpoint,
		error,
	) {
		return connectref.ConnectEndpoint{URL: fake.URL(fake.NewTicket())}, nil
	}
}

func dialFake(
	t *testing.T,
	fake *testutil.FakeWS,
) (transport *wsconn.WsconnTransport) {
	t.Helper()
	transport, err := wsconn.DialWsconn(t.Context(), freshTickets(fake))
	require.NoError(t, err)
	t.Cleanup(func() { _ = transport.Close() })
	return transport
}

func TestWsconnTransport_RoundTripThroughJSONRPC(t *testing.T) {
	fake := testutil.NewFakeWS(t, "proto")
	rpc := jsonrpcconn.NewJSONRPCTransport(dialFake(t, fake))
	t.Cleanup(func() { _ = rpc.Close() })
	type outcome struct {
		raw json.RawMessage
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		raw, err := rpc.Call(t.Context(), "ping", map[string]int{"n": 1})
		done <- outcome{raw, err}
	}()
	var req jsonrpcRequest
	require.NoError(t, json.Unmarshal(<-fake.Frames, &req))
	require.Equal(t, "ping", req.Method)
	require.NoError(t, fake.Send([]byte(`{"jsonrpc":"2.0","id":`+string(req.ID)+`,"result":{"ok":true}}`)))

	result := <-done
	require.NoError(t, result.err)
	require.JSONEq(t, `{"ok":true}`, string(result.raw))

	require.NoError(t, fake.Send([]byte(`{"jsonrpc":"2.0","id":7,"method":"ask","params":{}}`)))
	frame := <-rpc.Frames()
	require.Equal(t, "ask", frame.Method)
	require.NoError(t, rpc.Reply(frame.ID, json.RawMessage(`"yes"`)))
	require.JSONEq(t, `{"jsonrpc":"2.0","id":7,"result":"yes"}`, string(<-fake.Frames))
}

func TestWsconnTransport_FrameWithEmbeddedNewlineIsOneMessage(t *testing.T) {
	fake := testutil.NewFakeWS(t)
	transport := dialFake(t, fake)
	msg := []byte("{\"a\":\n1}")

	require.NoError(t, transport.Send(msg))
	require.Equal(t, msg, <-fake.Frames)

	require.NoError(t, fake.Send(msg))
	got, err := transport.Recv()
	require.NoError(t, err)
	require.Equal(t, msg, got)
}

func TestWsconnTransport_DropFailsRecv(t *testing.T) {
	fake := testutil.NewFakeWS(t)
	transport := dialFake(t, fake)
	<-fake.Accepted
	failed := make(chan error, 1)
	go func() {
		_, err := transport.Recv()
		failed <- err
	}()

	fake.Drop()

	require.Error(t, <-failed)
}

func TestWsconnTransport_CloseIsIdempotentAndEndsRecv(t *testing.T) {
	fake := testutil.NewFakeWS(t)
	transport := dialFake(t, fake)
	failed := make(chan error, 1)
	go func() {
		_, err := transport.Recv()
		failed <- err
	}()
	var closers sync.WaitGroup
	for range 4 {
		closers.Go(func() { _ = transport.Close() })
	}
	closers.Wait()

	require.NoError(t, transport.Close())

	require.Error(t, <-failed)
	require.Error(t, transport.Send([]byte("{}")))
	_, err := transport.Recv()
	require.Error(t, err)
}

type jsonrpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
}
