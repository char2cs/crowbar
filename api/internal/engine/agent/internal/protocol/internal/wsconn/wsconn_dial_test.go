package wsconn_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/wsconn"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func staleTicketFake(t *testing.T) (
	fake *testutil.FakeWS,
	stale string,
) {
	t.Helper()
	fake = testutil.NewFakeWS(t)
	stale = fake.NewTicket()
	first, err := wsconn.Dial(t.Context(), func(context.Context) (
		connectref.Target,
		error,
	) {
		return connectref.Target{URL: fake.URL(stale)}, nil
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = first.Close() })
	return fake, stale
}

func TestDialWsconn_AFreshTicketOnTheSecondAttemptConnects(t *testing.T) {
	fake, stale := staleTicketFake(t)
	calls := 0

	transport, err := wsconn.Dial(t.Context(), func(context.Context) (
		connectref.Target,
		error,
	) {
		calls++
		if calls == 1 {
			return connectref.Target{URL: fake.URL(stale)}, nil
		}
		return connectref.Target{URL: fake.URL(fake.NewTicket())}, nil
	})

	require.NoError(t, err)
	require.Equal(t, 2, calls)
	require.NoError(t, transport.Close())
}

func TestDialWsconn_ATicketRejectedTwiceFailsAfterTwoAttempts(t *testing.T) {
	fake, stale := staleTicketFake(t)
	calls := 0

	_, err := wsconn.Dial(t.Context(), func(context.Context) (
		connectref.Target,
		error,
	) {
		calls++
		return connectref.Target{URL: fake.URL(stale)}, nil
	})

	require.Error(t, err)
	require.Equal(t, 2, calls)
}

func TestDialWsconn_SurfacesTheResolveError(t *testing.T) {
	boom := errors.New("boom")

	_, err := wsconn.Dial(t.Context(), func(context.Context) (
		connectref.Target,
		error,
	) {
		return connectref.Target{}, boom
	})

	require.ErrorIs(t, err, boom)
}
