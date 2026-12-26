package run_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/run"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/run/ledgerwrite"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

type fakeLedger struct {
	ownerErr  error
	onOwner   func()
	onImport  func(chatID string) error
	imported  []string
	importing map[string][]ledgerrow.Row
	landed    map[string][]ledgerrow.Row
	folds     int
}

func (f *fakeLedger) SessionOwner(
	context.Context,
	string,
	string,
) (
	string,
	bool,
	error,
) {
	if f.onOwner != nil {
		f.onOwner()
	}
	return "", false, f.ownerErr
}

func (f *fakeLedger) Import(
	_ context.Context,
	chatID string,
	rows []ledgerrow.Row,
) error {
	if f.onImport != nil {
		if err := f.onImport(chatID); err != nil {
			return err
		}
	}
	f.imported = append(f.imported, chatID)
	if f.importing == nil {
		f.importing = map[string][]ledgerrow.Row{}
	}
	f.importing[chatID] = rows
	return nil
}

func (f *fakeLedger) State(
	ctx context.Context,
	chatID string,
) (
	ledger.State,
	error,
) {
	f.folds++
	rows, err := f.Read(ctx, chatID, 0, 0)
	return ledger.Fold(chatID, rows), err
}

func (f *fakeLedger) Read(
	_ context.Context,
	chatID string,
	_ int64,
	_ int,
) (
	[]ledgerrow.Row,
	error,
) {
	return append(slices.Clone(f.importing[chatID]), f.landed[chatID]...), nil
}

func (f *fakeLedger) Append(
	context.Context,
	string,
	...ledgerrow.Row,
) (
	[]ledgerrow.Row,
	ledger.State,
	error,
) {
	return nil, ledger.State{}, nil
}

func (f *fakeLedger) ImportAfter(
	context.Context,
	string,
	int64,
	[]ledgerrow.Row,
) error {
	return nil
}

func TestConvertAll_StopsBeforeTheNextChatOnceCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &fakeLedger{onImport: func(string) error { cancel(); return nil }}
	cp := ledgercorpus.Marks{}

	_, err := run.ConvertAll(ctx, testDeps(), slog.Default(), ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}, inMemory(t, ledgercorpus.ChatB(), ledgercorpus.ChatA()))

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, []string{"chat-b"}, store.imported, "no chat is imported after the cancel")
	assert.Contains(t, cp, "chat-b")
}

func TestConvertAll_AsksTheStoreForNoChatsState(t *testing.T) {
	store := &fakeLedger{}

	_, err := run.ConvertAll(context.Background(), testDeps(), slog.Default(), ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: ledgercorpus.Marks{}, Notebook: ledgercorpus.Marks{}}, inMemory(t, ledgercorpus.ChatB(), ledgercorpus.ChatA()))

	require.NoError(t, err)
	assert.Equal(t, []string{"chat-b", "chat-a"}, store.imported)
	assert.Zero(t, store.folds, "each import is checked against the rows read back")
}

func TestConvertAll_ASessionOwnerFailureStopsTheStep(t *testing.T) {
	broken := errors.New("session index unreadable")
	store := &fakeLedger{ownerErr: broken}
	cp := ledgercorpus.Marks{}

	_, err := run.ConvertAll(context.Background(), testDeps(), slog.Default(), ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}, inMemory(t, ledgercorpus.ChatB()))

	require.ErrorIs(t, err, broken)
	require.NotErrorIs(t, err, run.ErrUnconvertible)
	assert.Empty(t, store.imported)
	assert.Empty(t, cp)
}

func TestConvertAll_AConversionThatPanicsSkipsOnlyItsChat(t *testing.T) {
	calls := 0
	store := &fakeLedger{onOwner: func() {
		if calls++; calls == 1 {
			crash()
		}
	}}
	cp := ledgercorpus.Marks{}
	log, got := ledgercorpus.Capture(func(r slog.Record) bool { return r.Level == slog.LevelError })

	n, err := run.ConvertAll(context.Background(), testDeps(), log, ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}, inMemory(t, ledgercorpus.ChatB(), ledgercorpus.ChatA()))

	require.NoError(t, err)
	assert.Equal(t, migratetally.Counts{"skipped_chats": 1}, n)
	assert.Equal(t, []string{"chat-a"}, store.imported)
	require.Len(t, *got, 1)
	assert.Contains(t, testutil.Attrs((*got)[0])["stack"].String(), "convertSafely")
}

func TestConvertAll_AChatWhoseImportFailsSkipsOnlyThatChat(t *testing.T) {
	for _, tc := range []struct {
		name  string
		fail  func()
		retry bool
		want  migratetally.Counts
	}{
		{"fails", func() {}, true, migratetally.Counts{"skipped_chats": 1, chatimport.RetryingChats: 1}},
		{"panics", crash, false, migratetally.Counts{"skipped_chats": 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeLedger{onImport: failingImport("chat-b", tc.fail)}
			cp := ledgercorpus.Notes{Marks: ledgercorpus.Marks{}, Notes: map[string]migratetally.Note{}}

			n, err := run.ConvertAll(context.Background(), testDeps(), slog.Default(), ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}, inMemory(t, ledgercorpus.ChatB(), ledgercorpus.ChatA()))

			require.NoError(t, err)
			assert.Equal(t, tc.want, n)
			assert.Equal(t, []string{"chat-a"}, store.imported)
			assert.Equal(t, tc.retry, cp.Notes[chatimport.SkippedKey("chat-b")].Counts["converter"] == 0, "a failed import is retried, a panic is not")
		})
	}
}

func crash() {
	var broken func()
	broken()
}

func failingImport(
	chatID string,
	fail func(),
) func(string) error {
	return func(id string) error {
		if id != chatID {
			return nil
		}
		fail()
		return errors.New("constraint failed")
	}
}

func TestConvertAll_EveryImportFailingFailsTheStep(t *testing.T) {
	full := errors.New("database or disk is full")
	store := &fakeLedger{onImport: func(string) error { return full }}
	cp := ledgercorpus.Notes{Marks: ledgercorpus.Marks{}, Notes: map[string]migratetally.Note{}}

	_, err := run.ConvertAll(context.Background(), testDeps(), slog.Default(), ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}, inMemory(t, ledgercorpus.ChatB(), ledgercorpus.ChatA()))

	require.ErrorIs(t, err, full)
	assert.Empty(t, cp.Notes)
}

func TestConvertAll_AnImportThatDidNotLandAsConvertedIsSkippedForGood(t *testing.T) {
	stray, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", ledgermarker.Marker{Kind: ledgermarker.Stopped})
	require.NoError(t, err)
	stray.Seq = int64(len(Convert(t, ledgercorpus.ChatB(), ledgercorpus.Nobody).Rows) + 1)
	store := &fakeLedger{landed: map[string][]ledgerrow.Row{"chat-b": {stray}}}
	cp := ledgercorpus.Notes{Marks: ledgercorpus.Marks{}, Notes: map[string]migratetally.Note{}}
	log, warned := ledgercorpus.Capture(func(r slog.Record) bool { return strings.HasPrefix(r.Message, "chatledger: skipped a chat") })

	n, err := run.ConvertAll(context.Background(), testDeps(), log, ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}, inMemory(t, ledgercorpus.ChatB(), ledgercorpus.ChatA()))

	require.NoError(t, err)
	assert.Equal(t, migratetally.Counts{"skipped_chats": 1}, n)
	assert.Equal(t, int64(chatimport.ConverterVersion), cp.Notes[chatimport.SkippedKey("chat-b")].Counts["converter"], "not tried again")
	require.Len(t, *warned, 1)
	assert.Equal(t, "chatledger: skipped a chat whose import did not land as converted; its rows are kept, it is not tried again", (*warned)[0].Message)
}

type storeFault int

func (f storeFault) Error() string { return fmt.Sprintf("database or disk is full (%d)", int(f)) }

func (f storeFault) Code() int { return int(f) }

func TestConvertAll_AStoreFaultStopsTheStepAndCostsNoAttempt(t *testing.T) {
	full := true
	store := &fakeLedger{onImport: func(chatID string) error {
		if chatID == "chat-a" && full {
			return fmt.Errorf("ledger: append to %s: %w", chatID, storeFault(13))
		}
		return nil
	}}
	cp := ledgercorpus.Notes{Marks: ledgercorpus.Marks{}, Notes: map[string]migratetally.Note{}}
	legacy := inMemory(t, ledgercorpus.ChatB(), ledgercorpus.ChatA())

	_, err := run.ConvertAll(context.Background(), testDeps(), slog.Default(), ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}, legacy)

	require.ErrorIs(t, err, storeFault(13))
	assert.Contains(t, cp.Marks, "chat-b")
	assert.Empty(t, cp.Notes, "no chat is charged for the store")
	full = false
	_, err = run.ConvertAll(context.Background(), testDeps(), slog.Default(), ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}, legacy)
	require.NoError(t, err)
	assert.Contains(t, cp.Marks, "chat-a")
}

func inMemory(
	t *testing.T,
	chats ...chat.Chat,
) chat.Home {
	t.Helper()
	byID := map[string]chat.Chat{}
	var ids []string
	for _, c := range chats {
		byID[c.ChatID] = c
		ids = append(ids, c.ChatID)
	}
	return chat.Home{Ids: ids, Load: func(
		_ context.Context,
		id string,
	) (
		chat.Chat,
		error,
	) {
		return byID[id], nil
	}}
}

func TestConvertAll_ReadsOnlyTheChatsItConverts(t *testing.T) {
	store := &fakeLedger{}
	cp := ledgercorpus.Notes{Marks: ledgercorpus.Marks{"chat-a": {chatimport.LegacyRecords: 1}}, Notes: map[string]migratetally.Note{}}
	legacy := inMemory(t, ledgercorpus.ChatB(), ledgercorpus.ChatA())
	load := legacy.Load
	var read []string
	legacy.Load = func(
		ctx context.Context,
		id string,
	) (
		chat.Chat,
		error,
	) {
		read = append(read, id)
		return load(ctx, id)
	}
	legacy.Counts = map[string]int64{"chat-a": 1}

	_, err := run.ConvertAll(context.Background(), testDeps(), slog.Default(), ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}, legacy)

	require.NoError(t, err)
	assert.Equal(t, []string{"chat-b"}, read)
}
