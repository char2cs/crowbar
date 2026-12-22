package ledger_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersession "github.com/char2cs/crowbar/api/internal/domain/ledger/session"
)

func boundS(
	t *testing.T,
	provider string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindSessionBound, "", ledgersession.Bound{
		Provider: provider, SessionID: "S", Cause: ledgersession.CauseAnnounced,
	})
}

func TestStore_ConcurrentClaimsOfOneSessionHaveOneWinner(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	errs := make([]error, 8)
	var all sync.WaitGroup
	for i := range errs {
		all.Go(func() { _, _, errs[i] = s.Append(ctx, fmt.Sprintf("c%d", i), boundS(t, "p")) })
	}
	all.Wait()

	var winners []string
	for i, err := range errs {
		if err == nil {
			winners = append(winners, fmt.Sprintf("c%d", i))
			continue
		}
		require.ErrorIs(t, err, ledgerstore.ErrSessionClaimed)
	}
	require.Len(t, winners, 1)
	owner, _, err := s.SessionOwner(ctx, "p", "S")
	require.NoError(t, err)
	assert.Equal(t, winners[0], owner)
}

func TestStore_ASessionCanBeBoundToOneChatOnly(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", boundS(t, "p"))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c2", prompt(t, "r1", "a"))
	require.NoError(t, err)

	_, st, err := s.Append(ctx, "c2", boundS(t, "p"), settle(t, "r1"))
	require.ErrorIs(t, err, ledgerstore.ErrSessionClaimed)
	assert.Equal(t, int64(1), st.Head(), "the whole Do is refused")
	_, _, err = s.Append(ctx, "c1", boundS(t, "p"))
	require.NoError(t, err, "rebinding a chat's own session is no claim")
	_, _, err = s.Append(ctx, "c2", boundS(t, "q"))
	require.NoError(t, err, "a session is owned per provider")

	owner, ok, err := s.SessionOwner(ctx, "p", "S")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "c1", owner)

	require.NoError(t, s.Forget(ctx, "c1"))
	_, ok, err = s.SessionOwner(ctx, "p", "S")
	require.NoError(t, err)
	assert.False(t, ok, "a forgotten chat owns nothing")
}

func movedS(
	t *testing.T,
	provider,
	from string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindSessionBound, "", ledgersession.Bound{
		Provider: provider, SessionID: "S", Cause: ledgersession.CauseMoved, From: from,
	})
}

func gaveUpS(
	t *testing.T,
	provider,
	to string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindSessionLost, "", ledgersession.Lost{
		Provider: provider, SessionID: "S", Reason: ledgersession.ReasonMovedAway, MovedTo: to,
	})
}

type sessionStep struct {
	chatID string
	row    ledgerrow.Row
}

func appendSteps(
	t *testing.T,
	s *ledgerstore.Store,
	steps []sessionStep,
) {
	t.Helper()
	for _, step := range steps {
		_, _, err := s.Append(t.Context(), step.chatID, step.row)
		require.NoError(t, err)
	}
}

func TestStore_AMovedSessionIsOwnedByTheChatThatTookIt(t *testing.T) {
	cases := map[string][]sessionStep{
		"given up first":       {{"c1", gaveUpS(t, "p", "c2")}, {"c2", movedS(t, "p", "c1")}},
		"taken without a loss": {{"c2", movedS(t, "p", "c1")}},
	}
	for name, steps := range cases {
		t.Run(name, func(t *testing.T) {
			s := newStore(t)
			ctx := context.Background()
			_, _, err := s.Append(ctx, "c1", boundS(t, "p"))
			require.NoError(t, err)
			appendSteps(t, s, steps)
			owner, _, err := s.SessionOwner(ctx, "p", "S")
			require.NoError(t, err)
			assert.Equal(t, "c2", owner)
			_, _, err = s.Append(ctx, "c3", movedS(t, "p", "c1"))
			require.ErrorIs(t, err, ledgerstore.ErrSessionClaimed, "a move from a chat that no longer holds it takes nothing")
			_, _, err = s.Append(ctx, "c1", boundS(t, "p"))
			require.ErrorIs(t, err, ledgerstore.ErrSessionClaimed, "the chat that gave it up cannot bind it back")
		})
	}
}
