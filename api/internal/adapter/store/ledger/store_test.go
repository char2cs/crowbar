package ledger_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/window"
)

var (
	_ ledgerport.Ledger = (*ledgerstore.Store)(nil)
	_ ledgerport.Reader = (*ledgerstore.Store)(nil)
	_ ledgerport.Sweep  = (*ledgerstore.Store)(nil)
	_ ledgerport.Owners = (*ledgerstore.Store)(nil)
	_ ledgerport.Refs   = (*ledgerstore.Store)(nil)
	_ window.Trimmer    = (*ledgerstore.Store)(nil)
	_ deadletter.Store  = (*ledgerstore.Store)(nil)
	_ ledgerport.Feed   = (*ledgerstore.Store)(nil)
)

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

func started(
	t *testing.T,
	requestID string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindTurnStarted, "T-"+requestID, ledgerturn.Started{RequestID: requestID})
}

func seqs(rows []ledgerrow.Row) (out []int64) {
	for _, r := range rows {
		out = append(out, r.Seq)
	}
	return out
}

func TestStore_AppendAssignsContiguousSeqsFromOne(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()

	rows, st, err := s.Append(ctx, "c1", prompt(t, "r1", "a"), started(t, "r1"), prompt(t, "r2", "b"))
	require.NoError(t, err)
	assert.Equal(t, []int64{1, 2, 3}, seqs(rows))
	assert.Equal(t, int64(3), st.Head())
	for _, r := range rows {
		assert.Equal(t, "c1", r.ChatID)
		assert.True(t, fixedNow().Equal(r.At), "At is the store clock's")
	}

	other, _, err := s.Append(ctx, "c2", prompt(t, "r9", "z"))
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, seqs(other))

	read, err := s.Read(ctx, "c1", 0, 0)
	require.NoError(t, err)
	require.Len(t, read, 3)
	assert.True(t, fixedNow().Equal(read[0].At), "At round-trips through the table")
	assert.JSONEq(t, string(rows[0].Body), string(read[0].Body))
}

func TestStore_ConcurrentAppendsGetContiguousSeqsPublishedInOrder(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	var mu sync.Mutex
	var recorded []int64
	s.Subscribe(func(
		chatID string,
		rows []ledgerrow.Row,
		_ ledger.State,
	) {
		mu.Lock()
		defer mu.Unlock()
		recorded = append(recorded, seqs(rows)...)
	})

	rows := make([]ledgerrow.Row, 50)
	for i := range rows {
		rows[i] = mustRow(t, ledgerrow.KindUserMessage, fmt.Sprintf("T%d", i),
			ledgerprompt.UserMessage{Text: "typed", Origin: ledgerprompt.OriginProvider})
	}
	var wg sync.WaitGroup
	errs := make(chan error, len(rows))
	for _, r := range rows {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := s.Append(ctx, "c1", r)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}

	want := make([]int64, 50)
	for i := range want {
		want[i] = int64(i + 1)
	}
	assert.Equal(t, want, recorded)
	read, err := s.Read(ctx, "c1", 0, 0)
	require.NoError(t, err)
	assert.Len(t, read, 50)
}

func proposeIfIdle(r ledgerrow.Row) func(ledger.State) (
	[]ledgerrow.Row,
	error,
) {
	return func(st ledger.State) (
		[]ledgerrow.Row,
		error,
	) {
		if len(st.PendingPrompts()) > 0 {
			return nil, nil
		}
		return []ledgerrow.Row{r}, nil
	}
}

func TestStore_DoSeesTheStateItDecidesAgainst(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	start := make(chan struct{})
	type outcome struct {
		rows []ledgerrow.Row
		err  error
	}
	results := make(chan outcome, 2)
	var wg sync.WaitGroup
	for _, r := range []ledgerrow.Row{prompt(t, "r1", "text"), prompt(t, "r2", "text")} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			rows, _, err := s.Do(ctx, "c1", proposeIfIdle(r))
			results <- outcome{rows, err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	committed := 0
	for got := range results {
		require.NoError(t, got.err)
		committed += len(got.rows)
	}
	assert.Equal(t, 1, committed, "exactly one decision may see an empty chat")
	st, err := s.State(ctx, "c1")
	require.NoError(t, err)
	assert.Equal(t, int64(1), st.Head())
}

func TestStore_DoWithNoRowsCommitsNothingAndPublishesNothing(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	published := 0
	s.Subscribe(func(
		string,
		[]ledgerrow.Row,
		ledger.State,
	) {
		published++
	})

	rows, st, err := s.Do(ctx, "c1", func(ledger.State) (
		[]ledgerrow.Row,
		error,
	) {
		return nil, nil
	})
	require.NoError(t, err)
	assert.Empty(t, rows)
	assert.Equal(t, int64(0), st.Head())
	assert.Zero(t, published)

	refused := errors.New("refused")
	_, _, err = s.Do(ctx, "c1", func(ledger.State) (
		[]ledgerrow.Row,
		error,
	) {
		return nil, refused
	})
	require.ErrorIs(t, err, refused)
	assert.Zero(t, published)
}

func TestStore_SubscriberRunsAfterCommit(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	readBack := make(chan []ledgerrow.Row, 1)
	s.Subscribe(func(
		chatID string,
		_ []ledgerrow.Row,
		st ledger.State,
	) {
		rows, err := s.Read(ctx, chatID, 0, 0)
		require.NoError(t, err)
		assert.Equal(t, int64(2), st.Head())
		readBack <- rows
	})

	_, _, err := s.Append(ctx, "c1", prompt(t, "r1", "a"), started(t, "r1"))
	require.NoError(t, err)
	assert.Equal(t, []int64{1, 2}, seqs(<-readBack))
}

func TestStore_RejectsMalformedRowsAtomically(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	malformed := prompt(t, "r2", "b")
	malformed.TurnID = ""

	_, _, err := s.Append(ctx, "c1", prompt(t, "r1", "a"), malformed)
	require.Error(t, err)

	read, err := s.Read(ctx, "c1", 0, 0)
	require.NoError(t, err)
	assert.Empty(t, read)
	st, err := s.State(ctx, "c1")
	require.NoError(t, err)
	assert.Equal(t, int64(0), st.Head())
	_, ok := st.Receipt("r1")
	assert.False(t, ok)
}

func TestStore_StateSurvivesReopenWithManyRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), ledgerstore.FileName)
	ctx := context.Background()
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)

	batch := make([]ledgerrow.Row, 0, 100)
	for i := range 2500 {
		id := fmt.Sprintf("r%d", i)
		next := settle
		if i%3 == 0 {
			next = started
		}
		batch = append(batch, prompt(t, id, "text "+id), next(t, id))
		if len(batch) >= 100 {
			_, _, err = s.Append(ctx, "c1", batch...)
			require.NoError(t, err)
			batch = batch[:0]
		}
	}
	_, before, err := s.Append(ctx, "c1", prompt(t, "last", "still pending"))
	require.NoError(t, err)
	require.Equal(t, int64(5001), before.Head())
	closeDB(t, db)

	reopened, err := ledgerstore.Open(t.Context(), openDB(t, path), clock)
	require.NoError(t, err)
	after, err := reopened.State(ctx, "c1")
	require.NoError(t, err)

	assert.Equal(t, before.Head(), after.Head())
	assert.Equal(t, before.PendingPrompts(), after.PendingPrompts())
	for _, id := range []string{"r0", "r1", "r2499"} {
		want, ok := before.Receipt(id)
		require.True(t, ok)
		got, ok := after.Receipt(id)
		require.True(t, ok)
		assert.Equal(t, want, got, id)
	}
}

func TestStore_ForgetErasesAChat(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", prompt(t, "r1", "a"))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c2", prompt(t, "r2", "b"))
	require.NoError(t, err)

	require.NoError(t, s.Forget(ctx, "c1"))

	read, err := s.Read(ctx, "c1", 0, 0)
	require.NoError(t, err)
	assert.Empty(t, read)
	st, err := s.State(ctx, "c1")
	require.NoError(t, err)
	assert.Equal(t, int64(0), st.Head())
	open, err := s.OpenChats(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"c2"}, open)
	kept, err := s.Read(ctx, "c2", 0, 0)
	require.NoError(t, err)
	assert.Len(t, kept, 1)

	again, _, err := s.Append(ctx, "c1", prompt(t, "r3", "c"))
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, seqs(again), "a forgotten chat starts over from seq 1")
}

func TestStore_ReportsAClosedDatabase(t *testing.T) {
	db, err := storesqlite.OpenDB(filepath.Join(t.TempDir(), ledgerstore.FileName))
	require.NoError(t, err)
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)
	ctx := context.Background()
	_, _, err = s.Append(ctx, "warm", prompt(t, "r1", "a"))
	require.NoError(t, err)
	closeDB(t, db)

	_, _, err = s.Append(ctx, "warm", prompt(t, "r2", "b"))
	require.Error(t, err)
	_, err = s.State(ctx, "cold")
	require.Error(t, err)
	_, _, err = s.Watch(ctx, "cold")
	require.Error(t, err)
	_, err = s.OpenChats(ctx)
	require.Error(t, err)
	_, _, err = s.SessionOwner(ctx, "p", "S")
	require.Error(t, err)
	require.Error(t, s.Forget(ctx, "warm"))
	_, err = s.BlobRefs(ctx, "warm")
	require.Error(t, err)
	_, err = s.RefsInUse(ctx, []string{"sha256:in"})
	require.Error(t, err)
	_, _, _, err = s.RunnerStart(ctx, "r1")
	require.Error(t, err)
	require.Error(t, s.DeadLetter(ctx, ledgerstore.DeadLetter{Reason: "x"}))
	_, err = s.DeadLetterCount(ctx, "x")
	require.Error(t, err)
	require.Error(t, s.View(ctx, "cold", func(ledger.State) error { return nil }))
	require.Error(t, s.Import(ctx, "cold", nil))
	_, _, err = s.Do(ctx, "cold", func(ledger.State) (
		[]ledgerrow.Row,
		error,
	) {
		return nil, nil
	})
	require.Error(t, err)
	st, err := s.State(ctx, "warm")
	require.NoError(t, err, "a failed write leaves the cached state as it was")
	assert.Equal(t, int64(1), st.Head())

	_, err = ledgerstore.Open(t.Context(), db, clock)
	require.Error(t, err)
}

func TestStore_ViewReportsItsFunctionsError(t *testing.T) {
	boom := errors.New("boom")
	assert.ErrorIs(t, newStore(t).View(context.Background(), "c1", func(ledger.State) error { return boom }), boom)
}

func TestStore_ViewHoldsTheChatsWriter(t *testing.T) {
	s := newStore(t)

	require.NoError(t, s.View(t.Context(), "c1", func(ledger.State) error {
		assert.False(t, s.WriterIdle("c1"), "a commit waits for the view")
		return nil
	}))
	assert.True(t, s.WriterIdle("c1"), "the view gave the writer back")
}

func TestStore_AnImportLeavesNoStateHeld(t *testing.T) {
	s := newStore(t)
	r := mustRow(t, ledgerrow.KindUserMessage, "T1", ledgerprompt.UserMessage{Text: "hi", Origin: ledgerprompt.OriginProvider})
	r.ChatID, r.Seq, r.At = "c1", 1, time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)

	require.NoError(t, s.Import(t.Context(), "c1", []ledgerrow.Row{r}))

	assert.False(t, s.HoldsState("c1"), "the import's fold is not kept")
	st, err := s.State(t.Context(), "c1")
	require.NoError(t, err)
	assert.Equal(t, int64(1), st.Head(), "the next touch folds the imported rows")
}

func TestStore_KeepsOnlyAFixedNumberOfIdleChatsStates(t *testing.T) {
	s := newStore(t)
	for i := range 500 {
		_, _, err := s.Append(t.Context(), fmt.Sprintf("c%d", i), prompt(t, "r1", "a"))
		require.NoError(t, err)
	}

	held := 0
	for i := range 500 {
		if s.HoldsState(fmt.Sprintf("c%d", i)) {
			held++
		}
	}

	assert.LessOrEqual(t, held, 64)
	st, err := s.State(t.Context(), "c0")
	require.NoError(t, err)
	assert.Len(t, st.PendingPrompts(), 1, "a dropped state is folded again from its rows")
}

func TestStore_ReleaseDropsTheStateAndKeepsTheRows(t *testing.T) {
	s := newStore(t)
	_, _, err := s.Append(t.Context(), "c1", prompt(t, "r1", "a"))
	require.NoError(t, err)
	_, changed, err := s.Watch(t.Context(), "c1")
	require.NoError(t, err)

	s.Release("c1")

	assert.False(t, s.HoldsState("c1"))
	select {
	case <-changed:
	default:
		t.Fatal("a released chat wakes its watchers")
	}
	st, err := s.State(t.Context(), "c1")
	require.NoError(t, err)
	assert.Len(t, st.PendingPrompts(), 1)
}

func TestStore_ReasonsAndSendersSurviveAReopen(t *testing.T) {
	tests := []struct {
		name   string
		sent   background.Author
		close  ledgerrow.Row
		sender background.Author
		reason string
		detail string
		kind   string
	}{
		{
			name:   "an extension's message stopped by the time limit",
			sent:   background.AuthorExtension,
			close:  mustRow(t, ledgerrow.KindTurnEnded, "T-r1", ledgerturn.Ended{Status: "interrupted", Reason: ledgerturn.ReasonTimedOut}),
			sender: background.AuthorExtension,
			reason: ledgerturn.ReasonTimedOut,
		},
		{
			name:   "a row from before senders, failed at the limit",
			close:  mustRow(t, ledgerrow.KindTurnFailed, "T-r1", ledgerturn.Failed{Reason: ledgerturn.ReasonTurnFailed, Detail: "until 15:00", Kind: "limit"}),
			sender: background.AuthorPerson,
			reason: ledgerturn.ReasonTurnFailed, detail: "until 15:00", kind: "limit",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ledgerstore.FileName)
			db, err := storesqlite.OpenDB(path)
			require.NoError(t, err)
			s, err := ledgerstore.Open(t.Context(), db, clock)
			require.NoError(t, err)
			sent := mustRow(t, ledgerrow.KindUserMessage, "T-r1", ledgerprompt.UserMessage{
				RequestID: "r1", Text: "go", Origin: ledgerprompt.OriginCrowbar, Sender: tc.sent,
			})
			_, _, err = s.Append(t.Context(), "c1", sent, started(t, "r1"), tc.close)
			require.NoError(t, err)
			closeDB(t, db)

			reopened, err := ledgerstore.Open(t.Context(), openDB(t, path), clock)
			require.NoError(t, err)
			after, err := reopened.State(t.Context(), "c1")
			require.NoError(t, err)

			message, ok := after.Receipt("r1")
			require.True(t, ok)
			assert.Equal(t, tc.sender, message.Sender)
			last, ok := after.LastTurn()
			require.True(t, ok)
			assert.Equal(t, tc.reason, last.Reason)
			assert.Equal(t, tc.detail, last.Detail)
			assert.Equal(t, tc.kind, last.Kind)
		})
	}
}
