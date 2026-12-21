package read_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/plan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/read"
	"github.com/char2cs/crowbar/api/internal/core/home"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func kindsOf(rows []row.Row) (
	kinds []row.Kind,
) {
	for _, r := range rows {
		kinds = append(kinds, r.Kind)
	}
	return kinds
}

func isUnreadableMarker(
	t *testing.T,
	r row.Row,
) bool {
	t.Helper()
	return r.Kind == row.KindMarker && fixture.Body[ledgermarker.Marker](t, r).Kind == ledgermarker.Unreadable
}

func TestReadLegacy_ReadsWithoutWriting(t *testing.T) {
	h := testutil.FixtureHome(t)
	want := fixture.ChatA()
	want.Runners = []dialogue.Runner{{ID: "run-1", ChatID: want.ChatID, ProviderID: "claude"}}
	fixture.WriteLegacy(t, h, want)
	before := fixture.Files(t, h.Root())

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	assert.Equal(t, []legacychat.Chat{want}, got)
	assert.Equal(t, before, fixture.Files(t, h.Root()), "reading created, removed or changed no file")
	assert.NoFileExists(t, filepath.Join(h.Store(), legacydb.ActivityDB+"-wal"))
	assert.NoFileExists(t, filepath.Join(h.Store(), legacydb.ActivityDB+"-shm"))
}

func TestReadLegacy_AHomeWithoutLegacyRecordsIsEmpty(t *testing.T) {
	h := testutil.FixtureHome(t)

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	assert.Empty(t, got)
	assert.NoDirExists(t, h.Store(), "reading created nothing")
}

func TestReadLegacy_AnUnreadablePromptIsNamedNotFatal(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "chats/chat-z/"+legacydb.PromptsDir+"/bad.json", "{not json")
	testutil.WriteFile(t, h, "chats/chat-z/"+legacydb.PromptsDir+"/.prompt-request-123", "a temp file")

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "chat-z", got[0].ChatID)
	assert.Empty(t, got[0].Prompts)
	require.Len(t, got[0].Unreadable, 1)
	assert.Contains(t, got[0].Unreadable[0], "prompt bad.json: unreadable")
	_, err = convert.Chat(got[0], fixture.Nobody)
	require.ErrorIs(t, err, convert.ErrUnreadable)
	assert.Contains(t, err.Error(), got[0].Unreadable[0])
}

func TestReadLegacy_ARowItCannotReadIsNamedOnItsChatOnly(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	fixture.Spoil(t, h, legacydb.ActivityDB, "agent_turns", "started_at", "chat-b", "not-a-date")
	fixture.Spoil(t, h, legacydb.ActivityDB, "agent_interruptions", "seq", "chat-b", "four")

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, fixture.ChatA(), got[0], "the other chat reads as written")
	assert.Equal(t, "chat-b", got[1].ChatID)
	assert.Len(t, got[1].Turns, len(fixture.ChatB().Turns)-1)
	assert.Empty(t, got[1].Interruptions)
	require.Len(t, got[1].Unreadable, 2)
	assert.Contains(t, got[1].Unreadable[0], "agent_turns u-b1: started_at")
	assert.Contains(t, got[1].Unreadable[0], "not-a-date")
	assert.Contains(t, got[1].Unreadable[1], "agent_interruptions i-b1: seq")
}

func TestReadLegacy_AConversationWithNoSessionLosesOnlyItsBinding(t *testing.T) {
	for _, column := range []string{"session_id", "provider_id"} {
		t.Run(column, func(t *testing.T) { checkLostBinding(t, column) })
	}
}

func checkLostBinding(
	t *testing.T,
	column string,
) {
	t.Helper()
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	fixture.Spoil(t, h, legacydb.RunnerDB, "agent_chat_conversations", column, "chat-b", "")

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	res, err := convert.Chat(got[1], fixture.Nobody)
	require.NoError(t, err)
	assert.Equal(t, 1, res.LeftOut)
	kinds := kindsOf(res.Rows)
	assert.NotContains(t, kinds, row.KindSessionBound)
	assert.Contains(t, kinds, row.KindTurnStarted, "the history is kept")
	last := slices.IndexFunc(res.Rows, func(r row.Row) bool { return isUnreadableMarker(t, r) })
	require.GreaterOrEqual(t, last, 0, "the lost binding is shown")
	assert.Equal(t, "1 legacy record could not be converted", fixture.Body[ledgermarker.Marker](t, res.Rows[last]).Detail)
}

func TestReadLegacy_AConversationWithAnUnreadableTimeKeepsItsBinding(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	fixture.Spoil(t, h, legacydb.RunnerDB, "agent_chat_conversations", "first_seen_at", "chat-b", "garbled")

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	res, err := convert.Chat(got[1], fixture.Nobody)
	require.NoError(t, err)
	assert.Equal(t, 1, res.LeftOut)
	marker := fixture.RowsOf(res, row.KindMarker)
	assert.Equal(t, "1 legacy record was converted only in part", fixture.Body[ledgermarker.Marker](t, marker[len(marker)-1]).Detail)
	bound := fixture.RowsOf(res, row.KindSessionBound)
	require.Len(t, bound, 1)
	assert.Equal(t, "S-b", fixture.Body[session.Bound](t, bound[0]).SessionID)
	assert.Len(t, res.Rows, len(fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows)+1, "the history and a marker")
}

func TestReadLegacy_AConversationWithNoTimeIsDatedByTheLegacyFiles(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), legacychat.Chat{ChatID: "chat-c", Conversations: []dialogue.Conversation{{ChatID: "chat-c", ProviderID: "codex", SessionID: "S-c"}}})
	for _, column := range []string{"first_seen_at", "last_active_at"} {
		fixture.Spoil(t, h, legacydb.RunnerDB, "agent_chat_conversations", column, "chat-c", nil)
	}
	info, err := os.Stat(filepath.Join(h.Store(), legacydb.RunnerDB))
	require.NoError(t, err)

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	res := fixture.Convert(t, got[1], fixture.Nobody)
	require.NotEmpty(t, res.Rows)
	for _, r := range res.Rows {
		assert.Equal(t, convert.Micros(info.ModTime()), r.At, "%s", r.Kind)
	}
}

func readByVersion(version int) string {
	return map[int]string{
		4: "bfe3e5f348900ac762e74d895ca8d0e551938fe33832fa802370be44e07b20a0",
		5: "bfe3e5f348900ac762e74d895ca8d0e551938fe33832fa802370be44e07b20a0",
		6: "bfe3e5f348900ac762e74d895ca8d0e551938fe33832fa802370be44e07b20a0",
	}[version]
}

func TestReadLegacy_AChangedReaderRaisesTheConverterVersion(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	fixture.Spoil(t, h, legacydb.RunnerDB, "agent_chat_conversations", "session_id", "chat-b", "")
	fixture.Spoil(t, h, legacydb.RunnerDB, "agent_chat_conversations", "first_seen_at", "chat-a", "garbled")
	fixture.Spoil(t, h, legacydb.ActivityDB, "agent_turns", "seq", "chat-a", "four")
	fixture.Spoil(t, h, legacydb.ActivityDB, "agent_tool_calls", "duration_ms", "chat-a", "long")
	fixture.Spoil(t, h, legacydb.ActivityDB, "agent_choices", "multi", "chat-a", "maybe")

	got, err := readLegacy(context.Background(), h)
	require.NoError(t, err)
	raw, err := json.Marshal(got)
	require.NoError(t, err)
	sum := sha256.Sum256(raw)

	assert.Equal(t, readByVersion(plan.ConverterVersion), hex.EncodeToString(sum[:]))
}

func TestReadLegacy_NoSingleDamagedCellPanicsOrReachesAnotherChat(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	pristine := map[string][]byte{}
	for _, db := range []string{legacydb.ActivityDB, legacydb.RunnerDB} {
		raw, err := os.ReadFile(filepath.Join(h.Store(), db))
		require.NoError(t, err)
		pristine[db] = raw
	}
	cleanB := fixture.Convert(t, fixture.ChatB(), fixture.Nobody).Rows
	values := []string{
		"NULL", "''", "'abc'", "9223372036854775807", "99999999999999999999", "-1", "1.5", "x'fffe41'",
		"'a'||char(0)||'b'", `'{"a":1}garbage'`, "'0000-00-00 00:00:00'", "'2026/09/01 10:00'", "dup",
	}
	tables := map[string]string{
		"agent_chat_conversations": legacydb.RunnerDB, "agent_turns": legacydb.ActivityDB, "agent_tool_calls": legacydb.ActivityDB,
		"agent_subagents": legacydb.ActivityDB, "agent_interruptions": legacydb.ActivityDB, "agent_choices": legacydb.ActivityDB,
	}
	for table, db := range tables {
		for _, column := range columnsOf(t, filepath.Join(h.Store(), db), table) {
			damageColumn(t, h, pristine, cleanB, table, db, column, values)
		}
	}
}

func damageColumn(
	t *testing.T,
	h home.Home,
	pristine map[string][]byte,
	cleanB []row.Row,
	table string,
	db string,
	column string,
	values []string,
) {
	t.Helper()
	for _, v := range values {
		for name, raw := range pristine {
			require.NoError(t, os.WriteFile(filepath.Join(h.Store(), name), raw, 0o600))
		}
		if !damage(t, filepath.Join(h.Store(), db), table, column, v) {
			continue
		}
		damaged := table + "." + column + " = " + v
		chats, err := readLegacy(t.Context(), h)
		require.NoError(t, err, damaged)
		for _, chat := range chats {
			checkDamagedChat(t, chat, cleanB, damaged)
		}
	}
}

func checkDamagedChat(
	t *testing.T,
	chat legacychat.Chat,
	cleanB []row.Row,
	damaged string,
) {
	t.Helper()
	res, err := convertNoPanic(t, chat, damaged)
	if chat.ChatID == "chat-a" {
		require.NoError(t, err, "%s: no single cell skips the chat", damaged)
		shown := slices.ContainsFunc(res.Rows, func(r row.Row) bool { return isUnreadableMarker(t, r) })
		require.True(t, shown || len(chat.Unreadable) == 0, "%s: what was left out is shown", damaged)
		require.GreaterOrEqual(t, res.LeftOut, len(chat.Unreadable), damaged)
		require.Equal(t, res.LeftOut > 0, shown, "%s: the marker counts every record left out", damaged)
		require.Len(t, res.Skipped, res.LeftOut, "%s: every record named as left out is counted", damaged)
	}
	if chat.ChatID == "chat-b" {
		require.NoError(t, err, damaged)
		require.Equal(t, cleanB, res.Rows, damaged)
	}
}

func columnsOf(
	t *testing.T,
	path string,
	table string,
) (
	out []string,
) {
	t.Helper()
	conn := fixture.Writable(t, path)
	defer func() { require.NoError(t, conn.Close()) }()
	rows, err := conn.QueryContext(t.Context(), "SELECT name FROM pragma_table_info(?)", table)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		out = append(out, name)
	}
	require.NoError(t, rows.Err())
	require.NotEmpty(t, out, table)
	return out
}

func damage(
	t *testing.T,
	path string,
	table string,
	column string,
	v string,
) bool {
	t.Helper()
	if v == "dup" {
		v = "(SELECT " + column + " FROM " + table + " WHERE chat_id = 'chat-a' ORDER BY rowid DESC LIMIT 1)"
	}
	conn := fixture.Writable(t, path)
	defer func() { require.NoError(t, conn.Close()) }()
	_, err := conn.ExecContext(t.Context(), "PRAGMA synchronous=OFF")
	require.NoError(t, err)
	_, err = conn.ExecContext(t.Context(), "UPDATE "+table+" SET "+column+" = "+v+
		" WHERE rowid = (SELECT min(rowid) FROM "+table+" WHERE chat_id = 'chat-a')")
	return err == nil
}

func convertNoPanic(
	t *testing.T,
	chat legacychat.Chat,
	damaged string,
) (
	output.Result,
	error,
) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("%s: chat %s: the conversion panicked: %v", damaged, chat.ChatID, p)
		}
	}()
	return convert.Chat(chat, fixture.Nobody)
}

func readLegacy(
	ctx context.Context,
	h home.Home,
) (
	out []legacychat.Chat,
	err error,
) {
	src, err := read.OpenSource(ctx, h)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, src.Close()) }()
	ids, err := src.Ids(ctx)
	if err != nil {
		return nil, err
	}
	slices.Sort(ids)
	for _, id := range ids {
		chat, err := src.Load(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, chat)
	}
	return out, nil
}
