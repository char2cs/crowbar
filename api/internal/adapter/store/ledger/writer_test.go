package ledger_test

import (
	"context"
	"testing"
	"time"

	ledgersession "github.com/char2cs/crowbar/api/internal/domain/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func numbered(
	chatID string,
	start time.Time,
	rows ...ledgerrow.Row,
) []ledgerrow.Row {
	for i := range rows {
		rows[i].ChatID, rows[i].Seq, rows[i].At = chatID, int64(i+1), start.Add(time.Duration(i)*time.Second)
	}
	return rows
}

func TestStore_ImportKeepsSeqAndAtAndRefusesANonEmptyChat(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	var published int
	s.Subscribe(func(
		string,
		[]ledgerrow.Row,
		ledger.State,
	) {
		published++
	})
	then := time.Date(2025, 3, 4, 5, 6, 7, 891011000, time.UTC)
	rows := numbered("c1", then, boundS(t, "p"), prompt(t, "r1", "hi"), started(t, "r1"))

	require.NoError(t, s.Import(ctx, "c1", rows))

	got, err := s.Read(ctx, "c1", 0, 0)
	require.NoError(t, err)
	assert.Equal(t, rows, got, "seq and time are the import's, not the store clock's")
	assert.Zero(t, published, "an import publishes nothing")
	st, err := s.State(ctx, "c1")
	require.NoError(t, err)
	assert.Equal(t, int64(3), st.Head())
	assert.True(t, st.HasOpenWork())
	open, err := s.OpenChats(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"c1"}, open, "the head row is kept with the rows")
	owner, ok, err := s.SessionOwner(ctx, "p", "S")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "c1", owner, "the session index is kept with the rows")

	err = s.Import(ctx, "c1", numbered("c1", then, prompt(t, "r2", "again")))
	require.ErrorIs(t, err, ledgerstore.ErrChatNotEmpty)
	_, _, err = s.Append(ctx, "c2", prompt(t, "r3", "live"))
	require.NoError(t, err)
	require.ErrorIs(t, s.Import(ctx, "c2", numbered("c2", then, prompt(t, "r4", "x"))), ledgerstore.ErrChatNotEmpty)
}

func TestStore_ImportRefusesRowsItCannotKeepAsGiven(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	then := time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)
	gap := numbered("c1", then, prompt(t, "r1", "a"), prompt(t, "r2", "b"))
	gap[1].Seq = 3
	malformed := numbered("c1", then, mustRow(t, ledgerrow.KindTurnStarted, "", turn.Started{}))
	foreign := numbered("c2", then, prompt(t, "r1", "a"))

	for name, rows := range map[string][]ledgerrow.Row{"gap": gap, "malformed": malformed, "another chat's": foreign} {
		require.ErrorIs(t, s.Import(ctx, "c1", rows), ledgerrow.ErrMalformed, name)
	}
	_, _, err := s.Append(ctx, "c3", boundS(t, "p"))
	require.NoError(t, err)
	claimed := numbered("c1", then, boundS(t, "p"))
	require.ErrorIs(t, s.Import(ctx, "c1", claimed), ledgerstore.ErrSessionClaimed)
	got, err := s.Read(ctx, "c1", 0, 0)
	require.NoError(t, err)
	assert.Empty(t, got, "a refused import writes nothing")
	require.NoError(t, s.Import(ctx, "c1", nil), "nothing to import is no error")
}

func importedStore(
	t *testing.T,
	order []string,
	chats map[string][]ledgerrow.Row,
) *ledgerstore.Store {
	t.Helper()
	s := newStore(t)
	for _, chatID := range order {
		require.NoError(t, s.Import(t.Context(), chatID, chats[chatID]), chatID)
	}
	return s
}

func TestStore_ImportOfAMovedSessionReplaysInAnyChatOrder(t *testing.T) {
	then := time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)
	chats := map[string][]ledgerrow.Row{
		"c1": numbered("c1", then, boundS(t, "p"), gaveUpS(t, "p", "c2"), movedS(t, "p", "c2")),
		"c2": numbered("c2", then, movedS(t, "p", "c1"), gaveUpS(t, "p", "c1")),
		"c3": numbered("c3", then, boundS(t, "q"), gaveUpS(t, "q", "c4")),
		"c4": numbered("c4", then, movedS(t, "q", "c3")),
	}
	for name, order := range map[string][]string{"taker first": {"c2", "c1", "c4", "c3"}, "giver first": {"c1", "c2", "c3", "c4"}} {
		t.Run(name, func(t *testing.T) {
			s := importedStore(t, order, chats)
			ctx := context.Background()
			owner, _, err := s.SessionOwner(ctx, "p", "S")
			require.NoError(t, err)
			assert.Equal(t, "c1", owner, "moved to c2 and back")
			owner, _, err = s.SessionOwner(ctx, "q", "S")
			require.NoError(t, err)
			assert.Equal(t, "c4", owner)
		})
	}
}

func TestStore_ImportAfterExtendsTheHeadItWasGiven(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	then := time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)
	first := numbered("c1", then, boundS(t, "p"), prompt(t, "r1", "hi"))
	require.NoError(t, s.Import(ctx, "c1", first))
	more := numbered("c1", then.Add(time.Hour), boundS(t, "p"), prompt(t, "r2", "later"))[1:]
	more[0].Seq = 3

	require.ErrorIs(t, s.ImportAfter(ctx, "c1", 1, more), ledgerstore.ErrHeadMoved)
	require.NoError(t, s.ImportAfter(ctx, "c1", 2, more))

	got, err := s.Read(ctx, "c1", 0, 0)
	require.NoError(t, err)
	assert.Equal(t, append(first, more...), got, "seq and time are the import's")
	require.ErrorIs(t, s.ImportAfter(ctx, "c1", 2, more), ledgerstore.ErrHeadMoved, "a repeat cannot land twice")
}

func boundS(
	t *testing.T,
	provider string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindSessionBound, "", ledgersession.Bound{
		Provider: provider, SessionID: "S", Cause: ledgersession.CauseAnnounced,
	})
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

func fired(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestStore_WatchIsWokenByTheNextCommitToThatChatOnly(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", prompt(t, "r1", "a"))
	require.NoError(t, err)

	st, changed, err := s.Watch(ctx, "c1")
	require.NoError(t, err)
	assert.Len(t, st.PendingPrompts(), 1)
	_, _, err = s.Append(ctx, "c2", prompt(t, "r2", "b"))
	require.NoError(t, err)
	_, _, err = s.Do(ctx, "c1", func(ledger.State) (
		[]ledgerrow.Row,
		error,
	) {
		return nil, nil
	})
	require.NoError(t, err)
	assert.False(t, fired(changed), "another chat's commit, or a decision with no rows, changes nothing")

	_, _, err = s.Append(ctx, "c1", started(t, "r1"))
	require.NoError(t, err)
	assert.True(t, fired(changed))
	st, again, err := s.Watch(ctx, "c1")
	require.NoError(t, err)
	assert.Empty(t, st.PendingPrompts())
	assert.False(t, fired(again), "each commit arms a fresh signal")

	require.NoError(t, s.Forget(ctx, "c1"))
	assert.True(t, fired(again), "a forgotten chat wakes its watchers")
}
