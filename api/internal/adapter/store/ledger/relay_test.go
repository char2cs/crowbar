package ledger_test

import (
	"context"
	"testing"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersession "github.com/char2cs/crowbar/api/internal/domain/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func relayBound(
	t *testing.T,
	cause,
	from string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindSessionBound, "", ledgersession.Bound{
		Provider: "p", SessionID: "S", Cause: cause, From: from, RelayID: "R1",
	})
}

func TestStore_ARelayIdNamesTheChatWhoseBindingHoldsIt(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", relayBound(t, ledgersession.CauseAnnounced, ""))
	require.NoError(t, err)

	owner, ok, err := s.RelayOwner(ctx, "R1")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "c1", owner)

	_, ok, err = s.RelayOwner(ctx, "R-unknown")
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestStore_AMovedSessionTakesItsRelayIdToTheChatThatTookIt(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", relayBound(t, ledgersession.CauseAnnounced, ""))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c1", gaveUpS(t, "p", "c2"))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c2", relayBound(t, ledgersession.CauseMoved, "c1"))
	require.NoError(t, err)

	owner, _, err := s.RelayOwner(ctx, "R1")
	require.NoError(t, err)
	assert.Equal(t, "c2", owner)
}

func TestStore_AnotherChatCannotTakeARelayIdWithoutAMove(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", relayBound(t, ledgersession.CauseAnnounced, ""))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c2", mustRow(t, ledgerrow.KindSessionBound, "", ledgersession.Bound{
		Provider: "p", SessionID: "other", Cause: ledgersession.CauseAnnounced, RelayID: "R1",
	}))
	require.NoError(t, err)

	owner, _, err := s.RelayOwner(ctx, "R1")
	require.NoError(t, err)
	assert.Equal(t, "c1", owner)
}

func TestStore_AForgottenChatHoldsNoRelayId(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", relayBound(t, ledgersession.CauseAnnounced, ""))
	require.NoError(t, err)
	require.NoError(t, s.Forget(ctx, "c1"))

	_, ok, err := s.RelayOwner(ctx, "R1")
	require.NoError(t, err)
	assert.False(t, ok)
}
