package chatledger_test

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fixture "github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/run"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func TestBoot_AChatAnOlderBuildAddedAfterTheUpgradeIsConverted(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	fixture.Boot(t, h)
	fixture.WriteLegacy(t, h, fixture.ChatB())

	fixture.Boot(t, h)

	assert.Equal(t, fixture.Convert(t, fixture.ChatA(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-a"))
	assert.Equal(t, fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-b"))
	assert.Len(t, migratetest.Applied(t, h)[fixture.StepNumber], 2)
	backups, err := filepath.Glob(filepath.Join(h.MigrateDir(), "backups", "*.tar.gz"))
	require.NoError(t, err)
	assert.Len(t, backups, 1, "a later run only adds chats the ledger lacks: the upgrade's backup is the only one")
	before := testutil.TreeSnapshot(t, h)
	fixture.Boot(t, h)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}

func TestBoot_ALegacyFileDamagedAfterTheUpgradeIsAWarningNotAHalt(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	fixture.Boot(t, h)
	rows := fixture.Held(t, h, "chat-a")
	testutil.WriteFile(t, h, "state/store/"+chatdb.ActivityDB, "this is not a sqlite database, not even a little")
	before := testutil.TreeSnapshot(t, h)
	log, warned := fixture.Capture(testutil.AtLeast(slog.LevelWarn))

	require.NoError(t, fixture.BootLogging(t, h, log))

	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
	assert.Equal(t, rows, fixture.Held(t, h, "chat-a"))
	require.Len(t, *warned, 1)
	assert.Contains(t, testutil.Attrs((*warned)[0])["err"].String(), "not a database")
}

func TestBoot_ASkippedChatIsNotTriedAtEveryBoot(t *testing.T) {
	h := testutil.FixtureHome(t)
	broken := fixture.ChatB()
	broken.Runners = []dialogue.Runner{{ID: "", ChatID: broken.ChatID, ProviderID: "codex"}}
	fixture.WriteLegacy(t, h, fixture.ChatA(), broken)
	fixture.Boot(t, h)
	before := testutil.TreeSnapshot(t, h)

	fixture.Boot(t, h)

	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}

func TestPlan_LegacyFilesAsTheLastRunLeftThemAreOnlyStatted(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	fixture.Boot(t, h)
	notes := migratetest.Notes(t, h)[fixture.StepNumber]
	require.Contains(t, notes, chatimport.StampKey)

	plan, err := chatledger.Plan(t.Context(), migratestep.Env{Home: h, Notes: notes})
	require.NoError(t, err)
	assert.True(t, plan.Empty())

	testutil.WriteFile(t, h, "state/store/"+chatdb.ActivityDB, "not a database any more")
	_, err = chatledger.Plan(t.Context(), migratestep.Env{Home: h, Notes: notes})
	require.Error(t, err, "a changed stamp is counted again")
}

func TestBoot_ASkippedChatIsRetriedOnceTheConverterChanges(t *testing.T) {
	h := testutil.FixtureHome(t)
	broken := fixture.ChatB()
	broken.Runners = []dialogue.Runner{{ID: "", ChatID: broken.ChatID, ProviderID: "codex"}}
	fixture.WriteLegacy(t, h, broken)
	fixture.Boot(t, h)
	path := filepath.Join(h.MigrateDir(), "ledger.jsonl")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	now := strconv.Itoa(chatimport.ConverterVersion)
	older := strings.ReplaceAll(strings.ReplaceAll(string(raw),
		`"converter":`+now, `"converter":0`), `converter `+now, `converter 0`)
	require.NoError(t, os.WriteFile(path, []byte(older), 0o600))
	log, warned := fixture.Capture(testutil.Message("chatledger: skipped a chat that cannot be converted"))

	require.NoError(t, fixture.BootLogging(t, h, log))
	require.NoError(t, fixture.BootLogging(t, h, log))

	assert.Len(t, *warned, 1, "retried by the newer converter, then not again")
	assert.Equal(t, int64(chatimport.ConverterVersion), migratetest.Notes(t, h)[fixture.StepNumber][chatimport.SkippedKey("chat-b")].Counts["converter"])
}

func TestBoot_AHugeDamagedCellIsNamedShort(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	huge := strings.Repeat("x", 20<<20)
	fixture.Spoil(t, h, chatdb.ActivityDB, "agent_turns", "seq", "chat-a", huge)
	fixture.Spoil(t, h, chatdb.ActivityDB, "agent_turns", "role", "chat-b", huge)
	fixture.Spoil(t, h, chatdb.RunnerDB, "agent_chat_conversations", "first_seen_at", "chat-b", huge)
	log, warned := fixture.Capture(testutil.AtLeast(slog.LevelWarn))

	require.NoError(t, fixture.BootLogging(t, h, log))

	for _, r := range *warned {
		for k, v := range testutil.Attrs(r) {
			assert.Less(t, len(fmt.Sprint(v.Any())), 4096, "%s of %q", k, r.Message)
		}
	}
	info, err := os.Stat(filepath.Join(h.MigrateDir(), "ledger.jsonl"))
	require.NoError(t, err)
	assert.Less(t, info.Size(), int64(64<<10))
	named := slices.ContainsFunc(*warned, func(r slog.Record) bool {
		return strings.Contains(testutil.Attrs(r)["skipped"].String(), "…(20971520 bytes)")
	})
	assert.True(t, named, "the cell is named by its first bytes and its length")
}

func killAfterStamp(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	path := filepath.Join(h.MigrateDir(), "ledger.jsonl")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	lines := strings.SplitAfter(string(raw), "\n")
	last := -1
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], `"key":"`+chatimport.StampKey+`"`) {
			last = i
			break
		}
	}
	require.Positive(t, last)
	require.NoError(t, os.WriteFile(path, []byte(strings.Join(lines[:last+1], "")), 0o600))
}

func TestBoot_AChatWrittenToAfterAKilledRunNeverHaltsALaterOne(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	fixture.Boot(t, h)
	fixture.WriteLegacy(t, h, fixture.ChatB())
	fixture.Boot(t, h)
	killAfterStamp(t, h)
	fixture.Boot(t, h)
	r, err := row.NewRow(row.KindMarker, "", "", marker.Marker{Kind: marker.Stopped})
	require.NoError(t, err)
	fixture.AppendTo(t, h, "chat-b", r)
	later := fixture.ChatB()
	later.ChatID = "chat-c"
	later.Conversations = nil
	for i := range later.Turns {
		later.Turns[i].ChatID = "chat-c"
	}
	later.Interruptions = nil
	fixture.WriteLegacy(t, h, later)

	require.NoError(t, fixture.BootLogging(t, h, slog.Default()))

	assert.Len(t, fixture.Held(t, h, "chat-b"), len(fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows)+1)
	assert.NotEmpty(t, fixture.Held(t, h, "chat-c"))
}

func refuse(
	t *testing.T,
	h home.Home,
	chatID string,
) {
	t.Helper()
	require.NoError(t, run.WithStore(t.Context(), h, func(*ledgerstore.Store) error { return nil }))
	conn := fixture.Writable(t, filepath.Join(h.Store(), ledgerstore.FileName))
	when := ""
	if chatID != "" {
		when = "WHEN NEW.chat_id = '" + chatID + "' "
	}
	_, err := conn.ExecContext(t.Context(), "CREATE TRIGGER refuse BEFORE INSERT ON chat_ledger "+when+
		"BEGIN SELECT RAISE(ABORT, 'refused'); END")
	require.NoError(t, err)
	require.NoError(t, conn.Close())
}

func allow(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	conn := fixture.Writable(t, filepath.Join(h.Store(), ledgerstore.FileName))
	_, err := conn.ExecContext(t.Context(), "DROP TRIGGER refuse")
	require.NoError(t, err)
	require.NoError(t, conn.Close())
}

func TestBoot_AChatWhoseImportFailedIsTriedAgainAtTheNextBoot(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	refuse(t, h, "chat-b")
	fixture.Boot(t, h)
	require.Empty(t, fixture.Held(t, h, "chat-b"))
	allow(t, h)

	fixture.Boot(t, h)

	assert.Equal(t, fixture.Convert(t, fixture.ChatA(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-a"))
	assert.Equal(t, fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-b"))
	statsOnly(t, h)
}

func statsOnly(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	testutil.RequirePermissionEnforcement(t)
	for _, db := range []string{chatdb.ActivityDB, chatdb.RunnerDB} {
		path := filepath.Join(h.Store(), db)
		require.NoError(t, os.Chmod(path, 0))
		t.Cleanup(func() { require.NoError(t, os.Chmod(path, 0o600)) })
	}
	log, warned := fixture.Capture(testutil.AtLeast(slog.LevelWarn))
	require.NoError(t, fixture.BootLogging(t, h, log))
	assert.Empty(t, *warned, "the legacy records were read, not only statted")
}

func TestBoot_AChatWaitingForARetryThatLeavesTheLegacyFilesIsOwedNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	refuse(t, h, "chat-b")
	fixture.Boot(t, h)
	for db, tables := range map[string][]string{
		chatdb.RunnerDB:   {"agent_chat_conversations"},
		chatdb.ActivityDB: {"agent_turns", "agent_interruptions"},
	} {
		conn := fixture.Writable(t, filepath.Join(h.Store(), db))
		for _, table := range tables {
			_, err := conn.ExecContext(t.Context(), "DELETE FROM "+table+" WHERE chat_id = 'chat-b'")
			require.NoError(t, err)
		}
		require.NoError(t, conn.Close())
	}
	fixture.Boot(t, h)

	statsOnly(t, h)
}

func TestBoot_AChatWhoseImportKeepsFailingIsGivenUp(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	refuse(t, h, "chat-b")
	log, tried := fixture.Capture(func(r slog.Record) bool {
		return strings.HasPrefix(r.Message, "chatledger: skipped a chat whose import failed")
	})

	for range chatimport.ImportAttempts + 2 {
		require.NoError(t, fixture.BootLogging(t, h, log))
	}

	require.Len(t, *tried, chatimport.ImportAttempts)
	assert.Contains(t, (*tried)[0].Message, "the next boot tries it again")
	assert.Contains(t, (*tried)[chatimport.ImportAttempts-1].Message, "not tried again")
	assert.Equal(t, slog.LevelError, (*tried)[chatimport.ImportAttempts-1].Level, "a chat given up is said once, as an error")
	note := migratetest.Notes(t, h)[fixture.StepNumber][chatimport.SkippedKey("chat-b")]
	assert.Equal(t, int64(chatimport.ConverterVersion), note.Counts["converter"])
	assert.Equal(t, int64(chatimport.ImportAttempts), note.Counts["attempts"])
	assert.Contains(t, note.Detail, "refused")
	assert.Empty(t, fixture.Held(t, h, "chat-b"))
	before := testutil.TreeSnapshot(t, h)
	fixture.Boot(t, h)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}

func TestBoot_ALedgerRefusingEveryImportGivesUpNoChat(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	refuse(t, h, "")
	for range chatimport.ImportAttempts + 1 {
		require.Error(t, fixture.BootLogging(t, h, slog.Default()))
	}
	allow(t, h)

	require.NoError(t, fixture.BootLogging(t, h, slog.Default()))

	assert.Equal(t, fixture.Convert(t, fixture.ChatA(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-a"))
	assert.Equal(t, fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-b"))
}

func TestBoot_AChatWrittenToWhileItsImportWaitsSaysItsHistoryWasNotImported(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	refuse(t, h, "chat-b")
	fixture.Boot(t, h)
	allow(t, h)
	r, err := row.NewRow(row.KindMarker, "", "", marker.Marker{Kind: marker.Stopped})
	require.NoError(t, err)
	fixture.AppendTo(t, h, "chat-b", r)

	fixture.Boot(t, h)

	rows := fixture.Held(t, h, "chat-b")
	require.Len(t, rows, 2, "what was written, then the notice")
	assert.Equal(t, marker.Marker{Kind: marker.Unreadable, Detail: run.HistoryNotImported}, fixture.Body[marker.Marker](t, rows[1]))
	note := migratetest.Notes(t, h)[fixture.StepNumber][chatimport.SkippedKey("chat-b")]
	assert.Equal(t, int64(chatimport.ConverterVersion), note.Counts["converter"])
	before := testutil.TreeSnapshot(t, h)
	fixture.Boot(t, h)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h), "said once")
}

func TestSettled_OnlyARunThatLeftNoChatOutsideTheLedger(t *testing.T) {
	ran := map[string]migratetally.Note{chatimport.StampKey: {Detail: "converter 5\n"}}
	tests := []struct {
		name  string
		marks migratetally.Marks
		notes map[string]migratetally.Note
		want  bool
	}{
		{name: "never ran", want: false},
		{name: "ran and owes nothing", notes: ran, want: true},
		{name: "owes a retry", notes: map[string]migratetally.Note{chatimport.StampKey: {Counts: migratetally.Counts{chatimport.RetryingChats: 1}}}, want: false},
		{
			name:  "skipped a chat",
			notes: map[string]migratetally.Note{chatimport.StampKey: {}, chatimport.SkippedKey("c1"): {Detail: "unconvertible"}},
			want:  false,
		},
		{
			name:  "skipped a chat a later converter converted",
			marks: migratetally.Marks{"c1": {chatimport.LegacyRecords: 2}},
			notes: map[string]migratetally.Note{chatimport.StampKey: {}, chatimport.SkippedKey("c1"): {Detail: "unconvertible"}},
			want:  true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, chatledger.Settled(tc.marks, tc.notes))
		})
	}
}
