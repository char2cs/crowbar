package wsconn_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/jsonrpcwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/wsconn"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func freshTickets(fake *peer.FakeWS) func(context.Context) (connectref.Target, error) {
	return func(context.Context) (
		connectref.Target,
		error,
	) {
		return connectref.Target{URL: fake.URL(fake.NewTicket())}, nil
	}
}

func dialFake(
	t *testing.T,
	fake *peer.FakeWS,
) (transport jsonrpcwire.Transport) {
	t.Helper()
	transport, err := wsconn.Dial(t.Context(), freshTickets(fake))
	require.NoError(t, err)
	t.Cleanup(func() { _ = transport.Close() })
	return transport
}

func TestWsconnTransport_SendAndRecvRoundTrip(t *testing.T) {
	fake := peer.NewFakeWS(t, "proto")
	transport := dialFake(t, fake)

	require.NoError(t, transport.Send([]byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)))
	require.JSONEq(t, `{"jsonrpc":"2.0","id":1,"method":"ping"}`, string(<-fake.Frames))

	require.NoError(t, fake.Send([]byte(`{"jsonrpc":"2.0","id":7,"method":"ask","params":{}}`)))
	msg, err := transport.Recv()
	require.NoError(t, err)
	require.JSONEq(t, `{"jsonrpc":"2.0","id":7,"method":"ask","params":{}}`, string(msg))
}

func TestWsconnTransport_FrameWithEmbeddedNewlineIsOneMessage(t *testing.T) {
	fake := peer.NewFakeWS(t)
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
	fake := peer.NewFakeWS(t)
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
	fake := peer.NewFakeWS(t)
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
