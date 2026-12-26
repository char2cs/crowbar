package index_test

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"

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

func fixedNow() time.Time {
	return time.Date(2026, 10, 18, 9, 30, 0, 123456000, time.UTC)
}

func clock() time.Time { return fixedNow() }

func openDB(
	t *testing.T,
	path string,
) *gorm.DB {
	t.Helper()
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() { closeDB(t, db) })
	return db
}

func closeDB(
	t *testing.T,
	db *gorm.DB,
) {
	t.Helper()
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
}

func newStore(t *testing.T) *ledgerstore.Store {
	t.Helper()
	s, err := ledgerstore.Open(t.Context(), openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName)), clock)
	require.NoError(t, err)
	return s
}

func mustRow[B any](
	t *testing.T,
	kind ledgerrow.Kind,
	turnID string,
	body B,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	return r
}

func prompt(
	t *testing.T,
	requestID,
	text string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindUserMessage, "T-"+requestID, ledgerprompt.UserMessage{
		RequestID: requestID, Text: text, Origin: ledgerprompt.OriginCrowbar, Delivery: ledgerprompt.DeliveryRestart,
	})
}

func settle(
	t *testing.T,
	requestID string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindPromptSettled, "", ledgerprompt.Settled{
		RequestID: requestID, Reason: ledgerprompt.ReasonRunnerExited,
	})
}
