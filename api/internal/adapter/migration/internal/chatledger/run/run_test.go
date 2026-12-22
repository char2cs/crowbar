package run_test

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fixture "github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/read"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/run"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/run/ledgerwrite"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/turn"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerrunner "github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func TestApply_ConvertsEachChatOnceAndResumesFromItsCheckpoints(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	earlier := fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows
	fixture.AppendTo(t, h, "chat-b", earlier...)
	testutil.WriteFile(t, h, "migrate/ledger.jsonl",
		`{"v":1,"kind":"run.start","run":"r1","pending":[6]}`+"\n"+
			`{"v":1,"kind":"checkpoint","run":"r1","step":6,"name":"chat-ledger","key":"chat-b","counts":{"rows":`+
			strconv.Itoa(len(earlier))+`}}`+"\n")

	fixture.Boot(t, h)

	want := fixture.Convert(t, fixture.ChatA(), fixture.Nobody)
	assert.Equal(t, want.Rows, fixture.Held(t, h, "chat-a"))
	assert.Len(t, fixture.Held(t, h, "chat-b"), len(earlier), "a chat an earlier attempt marked done is not converted again")
	applied := migratetest.Applied(t, h)[fixture.StepNumber]
	require.Len(t, applied, 1)
	assert.Equal(t, migratetally.Counts{
		"rows": int64(len(want.Rows) + len(earlier)), "skipped_rows": int64(len(want.Skipped)), "legacy_records": fixture.Records(fixture.ChatA()),
	}, applied[0])

	before := testutil.TreeSnapshot(t, h)
	fixture.Boot(t, h)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h), "a second boot converts nothing")
}

func TestApply_AnImportAStoppedAttemptCommittedIsConverted(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	want := fixture.Convert(t, fixture.ChatA(), fixture.Nobody)
	require.NoError(t, run.WithStore(t.Context(), h, func(s *ledgerstore.Store) error {
		return s.Import(context.Background(), "chat-a", want.Rows)
	}))

	fixture.Boot(t, h)

	assert.Equal(t, want.Rows, fixture.Held(t, h, "chat-a"))
	assert.Equal(t, []migratetally.Counts{{
		"rows": int64(len(want.Rows)), "skipped_rows": int64(len(want.Skipped)), "legacy_records": fixture.Records(fixture.ChatA()),
	}},
		migratetest.Applied(t, h)[fixture.StepNumber])
}

func TestApply_AChatAlreadyInTheLedgerIsSkippedAndCounted(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	marker, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", ledgermarker.Marker{Kind: ledgermarker.Stopped})
	require.NoError(t, err)
	fixture.AppendTo(t, h, "chat-a", marker)

	fixture.Boot(t, h)

	rows := fixture.Held(t, h, "chat-a")
	require.Len(t, rows, 2, "a chat an intermediate build wrote keeps its rows, and says what it lacks")
	assert.Equal(t, ledgermarker.Marker{Kind: ledgermarker.Unreadable, Detail: run.HistoryNotImported}, fixture.Body[ledgermarker.Marker](t, rows[1]))
	assert.Equal(t, fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-b"))
	applied := migratetest.Applied(t, h)[fixture.StepNumber]
	require.Len(t, applied, 1)
	assert.Equal(t, int64(1), applied[0]["skipped_chats"])
}

func TestApply_TheEarlierChatKeepsASessionTwoChatsName(t *testing.T) {
	h := testutil.FixtureHome(t)
	later := fixture.ChatB()
	later.Conversations[0].ProviderID, later.Conversations[0].SessionID = "claude", "S-old"
	later.Conversations[0].FirstSeenAt = fixture.At(11, 0, 0)
	for i := range later.Turns {
		later.Turns[i].StartedAt = later.Turns[i].StartedAt.Add(3 * 60 * 60 * 1e9)
	}
	fixture.WriteLegacy(t, h, fixture.ChatA(), later)

	fixture.Boot(t, h)

	var conflict bool
	for _, r := range fixture.Held(t, h, "chat-b") {
		conflict = conflict || r.Kind == ledgerrow.KindMarker && fixture.Body[ledgermarker.Marker](t, r).Kind == ledgermarker.SessionConflict
		assert.NotEqual(t, ledgerrow.KindSessionBound, r.Kind)
	}
	assert.True(t, conflict)
}

func TestApply_AHomeWithoutLegacyRecordsCreatesNoLedger(t *testing.T) {
	h := testutil.FixtureHome(t)

	fixture.Boot(t, h)

	assert.NoFileExists(t, filepath.Join(h.Store(), ledgerstore.FileName))
	assert.Equal(t, []migratetally.Counts{nil}, migratetest.Applied(t, h)[fixture.StepNumber])
}

func landed(
	t *testing.T,
	h home.Home,
	chatID string,
	rows int64,
	adopted ...dialogue.Runner,
) (
	err error,
) {
	t.Helper()
	require.NoError(t, run.WithStore(t.Context(), h, func(s *ledgerstore.Store) error {
		err = run.LandedAsWritten(t.Context(), testDeps(), ledgerwrite.Store{History: s, Writer: s}, chat.Chat{ChatID: chatID, Runners: adopted}, rows)
		return nil
	}))
	return err
}

func TestLandedAsWritten_FailsUnlessTheChatHoldsWhatItWroteAtRest(t *testing.T) {
	h := testutil.FixtureHome(t)
	open, err := ledgerrow.NewRow(ledgerrow.KindUserMessage, "T-1", "", prompt.UserMessage{RequestID: "r1", Origin: prompt.OriginCrowbar})
	require.NoError(t, err)
	fixture.AppendTo(t, h, "chat-x", open)
	live, err := ledgerrow.NewRow(ledgerrow.KindRunnerStarted, "", "", ledgerrunner.Started{RunnerID: "run-1", Provider: "p"})
	require.NoError(t, err)
	fixture.AppendTo(t, h, "chat-y", live)

	require.ErrorIs(t, landed(t, h, "chat-x", 1), convert.ErrNotAtRest)
	require.ErrorIs(t, landed(t, h, "chat-y", 1), convert.ErrNotAtRest)
	require.NoError(t, landed(t, h, "chat-y", 1, dialogue.Runner{ID: "run-1"}), "a runner the old daemon left is the boot reconcile's to end")
	marker, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", ledgermarker.Marker{Kind: ledgermarker.Stopped})
	require.NoError(t, err)
	fixture.AppendTo(t, h, "chat-z", marker, marker)
	require.ErrorIs(t, landed(t, h, "chat-z", 1), run.ErrNotAsConverted)
	require.ErrorIs(t, landed(t, h, "chat-z", 3), run.ErrNotAsConverted)
	require.NoError(t, landed(t, h, "chat-z", 2))
}

func TestApply_LogsWhatItSkippedAndWhy(t *testing.T) {
	h := testutil.FixtureHome(t)
	a := fixture.ChatA()
	a.Interruptions = append(a.Interruptions, turn.Interruption{ID: "i-9", ChatID: a.ChatID, Kind: "weather", At: fixture.At(10, 9, 0)})
	fixture.WriteLegacy(t, h, a, fixture.ChatB())
	marker, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", ledgermarker.Marker{Kind: ledgermarker.Stopped})
	require.NoError(t, err)
	fixture.AppendTo(t, h, "chat-b", marker)
	log, recs := fixture.Capture(testutil.AtLeast(slog.LevelWarn))

	require.NoError(t, fixture.BootLogging(t, h, log))

	got := *recs
	require.Len(t, got, 2)
	assert.Equal(t, "chatledger: skipped a chat whose ledger already holds rows; its legacy history is not imported, and the chat says so", got[0].Message)
	assert.Equal(t, "chat-b", testutil.Attrs(got[0])["chat_id"].String())
	assert.Equal(t, "chatledger: skipped records", got[1].Message)
	assert.Equal(t, "chat-a", testutil.Attrs(got[1])["chat_id"].String())
	assert.Equal(t, `interruption i-9: unknown kind "weather"`, testutil.Attrs(got[1])["skipped"].String())
}

func TestApply_AChatThatCannotBeConvertedIsSkippedNotAHalt(t *testing.T) {
	h := testutil.FixtureHome(t)
	broken := fixture.ChatB()
	broken.Runners = []dialogue.Runner{{ID: "", ChatID: broken.ChatID, ProviderID: "codex"}}
	fixture.WriteLegacy(t, h, fixture.ChatA(), broken)
	before := fixture.Files(t, h.Store())
	log, got := fixture.Capture(testutil.Message("chatledger: skipped a chat that cannot be converted"))

	require.NoError(t, fixture.BootLogging(t, h, log))

	assert.Empty(t, fixture.Held(t, h, "chat-b"))
	assert.Equal(t, fixture.Convert(t, fixture.ChatA(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-a"), "the other chats still convert")
	require.Len(t, *got, 1)
	assert.Equal(t, "chat-b", testutil.Attrs((*got)[0])["chat_id"].String())
	applied := migratetest.Applied(t, h)[fixture.StepNumber]
	require.Len(t, applied, 1)
	assert.Equal(t, int64(1), applied[0]["skipped_chats"])
	assert.Equal(t, int64(len(fixture.Convert(t, fixture.ChatA(), fixture.Nobody).Skipped)), applied[0]["skipped_rows"])
	note := migratetest.Notes(t, h)[fixture.StepNumber][chatimport.SkippedKey("chat-b")]
	assert.Contains(t, note.Detail, "runner")
	assert.Equal(t, migratetally.Counts{chatimport.LegacyRecords: fixture.Records(broken), "converter": chatimport.ConverterVersion}, note.Counts)
	for path, stamp := range before {
		if filepath.Base(path) != ledgerstore.FileName && !strings.HasPrefix(filepath.Base(path), ledgerstore.FileName) {
			assert.Equal(t, stamp, fixture.Files(t, h.Store())[path], path)
		}
	}
}

func TestApply_ARowItCannotReadIsLeftOutOfItsChatAndShown(t *testing.T) {
	for _, tc := range []struct {
		db, table, column, shown string
	}{
		{chatdb.ActivityDB, "agent_turns", "started_at", "2 legacy records could not be converted"},
		{chatdb.ActivityDB, "agent_tool_calls", "duration_ms", "1 legacy record could not be converted"},
		{chatdb.ActivityDB, "agent_subagents", "ended_at", "2 legacy records could not be converted"},
		{chatdb.ActivityDB, "agent_interruptions", "display_order", "1 legacy record could not be converted"},
		{chatdb.ActivityDB, "agent_choices", "multi", "1 legacy record could not be converted"},
		{chatdb.RunnerDB, "agent_chat_conversations", "first_seen_at", "1 legacy record was converted only in part"},
	} {
		t.Run(tc.table, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
			fixture.Spoil(t, h, tc.db, tc.table, tc.column, "chat-a", "garbled")
			log, got := fixture.Capture(testutil.AtLeast(slog.LevelWarn))

			require.NoError(t, fixture.BootLogging(t, h, log))

			assert.Equal(t, fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-b"), "the other chat converts")
			require.NotEmpty(t, *got)
			attrs := testutil.Attrs((*got)[0])
			assert.Equal(t, "chat-a", attrs["chat_id"].String())
			logged := fmt.Sprint(attrs["err"].Any(), attrs["skipped"].Any())
			assert.Contains(t, logged, tc.table)
			assert.Contains(t, logged, tc.column+` "garbled"`)
			shown := fixture.Body[ledgermarker.Marker](t, lastLedgerRow(t, fixture.Held(t, h, "chat-a")))
			assert.Equal(t, ledgermarker.Unreadable, shown.Kind)
			assert.Equal(t, tc.shown, shown.Detail)
			assert.NotEmpty(t, shown.Records, "the marker names what it counts")
		})
	}
}

func lastLedgerRow(
	t *testing.T,
	rows []ledgerrow.Row,
) ledgerrow.Row {
	t.Helper()
	require.NotEmpty(t, rows)
	last := rows[len(rows)-1]
	if last.Kind != ledgerrow.KindRunnerStarted {
		return last
	}
	return rows[len(rows)-2]
}

func TestApply_AChatWithNothingReadableIsSkipped(t *testing.T) {
	h := testutil.FixtureHome(t)
	only := chat.Chat{ChatID: "chat-z", Turns: fixture.ChatB().Turns[:1]}
	only.Turns[0].ChatID = "chat-z"
	fixture.WriteLegacy(t, h, only, fixture.ChatB())
	fixture.Spoil(t, h, chatdb.ActivityDB, "agent_turns", "seq", "chat-z", "garbled")

	fixture.Boot(t, h)

	assert.Empty(t, fixture.Held(t, h, "chat-z"))
	assert.Contains(t, migratetest.Notes(t, h)[fixture.StepNumber][chatimport.SkippedKey("chat-z")].Detail, `seq "garbled"`)
	assert.Equal(t, fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-b"))
}

func TestApply_ALegacyDatabaseThatCannotBeReadHalts(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/store/"+chatdb.ActivityDB, "this is not a sqlite database, not even a little")

	err := fixture.BootLogging(t, h, slog.Default())

	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	assert.Equal(t, migratehalt.PlanFailed, halt.Reason)
	raw, readErr := os.ReadFile(filepath.Join(h.Store(), chatdb.ActivityDB))
	require.NoError(t, readErr)
	assert.Equal(t, "this is not a sqlite database, not even a little", string(raw))
}

func TestApply_AHomeAnOlderBuildLastWroteConverts(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	older := map[string][]string{
		chatdb.ActivityDB: {
			"agent_turns.status", "agent_turns.diff", "agent_turns.plan", "agent_turns.plan_updated_at",
			"agent_tool_calls.kind", "agent_tool_calls.locations", "agent_tool_calls.diff", "agent_tool_calls.subagent_id",
			"agent_subagents.messages", "agent_choices.answered_option_ids",
		},
		chatdb.RunnerDB: {"agent_chat_conversations.last_active_at"},
	}
	for db, cols := range older {
		conn := fixture.Writable(t, filepath.Join(h.Store(), db))
		for _, c := range cols {
			table, col, _ := strings.Cut(c, ".")
			_, err := conn.ExecContext(t.Context(), "ALTER TABLE "+table+" DROP COLUMN "+col)
			require.NoError(t, err)
		}
		require.NoError(t, conn.Close())
	}
	want := fixture.ChatA()
	for i := range want.Turns {
		want.Turns[i].Status, want.Turns[i].Diff, want.Turns[i].Plan = "", "", ""
	}
	for i := range want.Tools {
		want.Tools[i].Kind, want.Tools[i].Locations, want.Tools[i].Diff, want.Tools[i].SubagentID = "", "", "", ""
	}
	for i := range want.Subagents {
		want.Subagents[i].Messages = ""
	}
	for i := range want.Choices {
		want.Choices[i].AnsweredOptionIDs = ""
	}
	for i := range want.Conversations {
		want.Conversations[i].LastActiveAt = time.Time{}
	}

	fixture.Boot(t, h)

	assert.Equal(t, fixture.Convert(t, want, fixture.Nobody).Rows, fixture.Held(t, h, "chat-a"))
}

func testDeps() run.Deps {
	return run.Deps{
		Chat:    convert.Chat,
		AtRest:  convert.AtRest,
		Adopted: func(c chat.Chat) map[string]struct{} { return read.Adopted(c) },
	}
}
