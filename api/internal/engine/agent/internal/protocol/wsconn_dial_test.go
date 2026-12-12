package protocol_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func staleTicketFake(t *testing.T) (
	fake *testutil.FakeWS,
	stale string,
) {
	t.Helper()
	fake = testutil.NewFakeWS(t)
	stale = fake.NewTicket()
	first, err := protocol.DialWsconn(t.Context(), func(context.Context) (
		protocol.ConnectEndpoint,
		error,
	) {
		return protocol.ConnectEndpoint{URL: fake.URL(stale)}, nil
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = first.Close() })
	return fake, stale
}

func TestDialWsconn_AFreshTicketOnTheSecondAttemptConnects(t *testing.T) {
	fake, stale := staleTicketFake(t)
	calls := 0

	transport, err := protocol.DialWsconn(t.Context(), func(context.Context) (
		protocol.ConnectEndpoint,
		error,
	) {
		calls++
		if calls == 1 {
			return protocol.ConnectEndpoint{URL: fake.URL(stale)}, nil
		}
		return protocol.ConnectEndpoint{URL: fake.URL(fake.NewTicket())}, nil
	})

	require.NoError(t, err)
	require.Equal(t, 2, calls)
	require.NoError(t, transport.Close())
}

func TestDialWsconn_ATicketRejectedTwiceFailsAfterTwoAttempts(t *testing.T) {
	fake, stale := staleTicketFake(t)
	calls := 0

	_, err := protocol.DialWsconn(t.Context(), func(context.Context) (
		protocol.ConnectEndpoint,
		error,
	) {
		calls++
		return protocol.ConnectEndpoint{URL: fake.URL(stale)}, nil
	})

	require.Error(t, err)
	require.Equal(t, 2, calls)
}

func TestDialWsconn_SurfacesTheResolveError(t *testing.T) {
	boom := errors.New("boom")

	_, err := protocol.DialWsconn(t.Context(), func(context.Context) (
		protocol.ConnectEndpoint,
		error,
	) {
		return protocol.ConnectEndpoint{}, boom
	})

	require.ErrorIs(t, err, boom)
}
