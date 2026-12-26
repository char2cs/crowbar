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

	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/read"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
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
	return r.Kind == row.KindMarker && ledgercorpus.Body[ledgermarker.Marker](t, r).Kind == ledgermarker.Unreadable
}

func TestReadLegacy_ReadsWithoutWriting(t *testing.T) {
	h := testutil.FixtureHome(t)
	want := ledgercorpus.ChatA()
	want.Runners = []dialogue.Runner{{ID: "run-1", ChatID: want.ChatID, ProviderID: "claude"}}
	ledgercorpus.WriteLegacy(t, h, want)
	before := ledgercorpus.Files(t, h.Root())

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	assert.Equal(t, []chat.Chat{want}, got)
	assert.Equal(t, before, ledgercorpus.Files(t, h.Root()), "reading created, removed or changed no file")
	assert.NoFileExists(t, filepath.Join(h.Store(), chatdb.ActivityDB+"-wal"))
	assert.NoFileExists(t, filepath.Join(h.Store(), chatdb.ActivityDB+"-shm"))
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
	testutil.WriteFile(t, h, "chats/chat-z/"+chatdb.PromptsDir+"/bad.json", "{not json")
	testutil.WriteFile(t, h, "chats/chat-z/"+chatdb.PromptsDir+"/.prompt-request-123", "a temp file")

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "chat-z", got[0].ChatID)
	assert.Empty(t, got[0].Prompts)
	require.Len(t, got[0].Unreadable, 1)
	assert.Contains(t, got[0].Unreadable[0], "prompt bad.json: unreadable")
	_, err = convert.Chat(got[0], ledgercorpus.Nobody)
	require.ErrorIs(t, err, convert.ErrUnreadable)
	assert.Contains(t, err.Error(), got[0].Unreadable[0])
}

func TestReadLegacy_ARowItCannotReadIsNamedOnItsChatOnly(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA(), ledgercorpus.ChatB())
	ledgercorpus.Spoil(t, h, chatdb.ActivityDB, "agent_turns", "started_at", "chat-b", "not-a-date")
	ledgercorpus.Spoil(t, h, chatdb.ActivityDB, "agent_interruptions", "seq", "chat-b", "four")

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, ledgercorpus.ChatA(), got[0], "the other chat reads as written")
	assert.Equal(t, "chat-b", got[1].ChatID)
	assert.Len(t, got[1].Turns, len(ledgercorpus.ChatB().Turns)-1)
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
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA(), ledgercorpus.ChatB())
	ledgercorpus.Spoil(t, h, chatdb.RunnerDB, "agent_chat_conversations", column, "chat-b", "")

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	res, err := convert.Chat(got[1], ledgercorpus.Nobody)
	require.NoError(t, err)
	assert.Equal(t, 1, res.LeftOut)
	kinds := kindsOf(res.Rows)
	assert.NotContains(t, kinds, row.KindSessionBound)
	assert.Contains(t, kinds, row.KindTurnStarted, "the history is kept")
	last := slices.IndexFunc(res.Rows, func(r row.Row) bool { return isUnreadableMarker(t, r) })
	require.GreaterOrEqual(t, last, 0, "the lost binding is shown")
	assert.Equal(t, "1 legacy record could not be converted", ledgercorpus.Body[ledgermarker.Marker](t, res.Rows[last]).Detail)
}

func TestReadLegacy_AConversationWithAnUnreadableTimeKeepsItsBinding(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA(), ledgercorpus.ChatB())
	ledgercorpus.Spoil(t, h, chatdb.RunnerDB, "agent_chat_conversations", "first_seen_at", "chat-b", "garbled")

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	res, err := convert.Chat(got[1], ledgercorpus.Nobody)
	require.NoError(t, err)
	assert.Equal(t, 1, res.LeftOut)
	marker := ledgercorpus.RowsOf(res, row.KindMarker)
	assert.Equal(t, "1 legacy record was converted only in part", ledgercorpus.Body[ledgermarker.Marker](t, marker[len(marker)-1]).Detail)
	bound := ledgercorpus.RowsOf(res, row.KindSessionBound)
	require.Len(t, bound, 1)
	assert.Equal(t, "S-b", ledgercorpus.Body[session.Bound](t, bound[0]).SessionID)
	assert.Len(t, res.Rows, len(Convert(t, ledgercorpus.ChatB(), ledgercorpus.Nobody).Rows)+1, "the history and a marker")
}

func TestReadLegacy_AConversationWithNoTimeIsDatedByTheLegacyFiles(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA(), chat.Chat{ChatID: "chat-c", Conversations: []dialogue.Conversation{{ChatID: "chat-c", ProviderID: "codex", SessionID: "S-c"}}})
	for _, column := range []string{"first_seen_at", "last_active_at"} {
		ledgercorpus.Spoil(t, h, chatdb.RunnerDB, "agent_chat_conversations", column, "chat-c", nil)
	}
	info, err := os.Stat(filepath.Join(h.Store(), chatdb.RunnerDB))
	require.NoError(t, err)

	got, err := readLegacy(context.Background(), h)

	require.NoError(t, err)
	res := Convert(t, got[1], ledgercorpus.Nobody)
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
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA(), ledgercorpus.ChatB())
	ledgercorpus.Spoil(t, h, chatdb.RunnerDB, "agent_chat_conversations", "session_id", "chat-b", "")
	ledgercorpus.Spoil(t, h, chatdb.RunnerDB, "agent_chat_conversations", "first_seen_at", "chat-a", "garbled")
	ledgercorpus.Spoil(t, h, chatdb.ActivityDB, "agent_turns", "seq", "chat-a", "four")
	ledgercorpus.Spoil(t, h, chatdb.ActivityDB, "agent_tool_calls", "duration_ms", "chat-a", "long")
	ledgercorpus.Spoil(t, h, chatdb.ActivityDB, "agent_choices", "multi", "chat-a", "maybe")

	got, err := readLegacy(context.Background(), h)
	require.NoError(t, err)
	raw, err := json.Marshal(got)
	require.NoError(t, err)
	sum := sha256.Sum256(raw)

	assert.Equal(t, readByVersion(chatimport.ConverterVersion), hex.EncodeToString(sum[:]))
}

func TestReadLegacy_NoSingleDamagedCellPanicsOrReachesAnotherChat(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA(), ledgercorpus.ChatB())
	pristine := map[string][]byte{}
	for _, db := range []string{chatdb.ActivityDB, chatdb.RunnerDB} {
		raw, err := os.ReadFile(filepath.Join(h.Store(), db))
		require.NoError(t, err)
		pristine[db] = raw
	}
	cleanB := Convert(t, ledgercorpus.ChatB(), ledgercorpus.Nobody).Rows
	values := []string{
		"NULL", "''", "'abc'", "9223372036854775807", "99999999999999999999", "-1", "1.5", "x'fffe41'",
		"'a'||char(0)||'b'", `'{"a":1}garbage'`, "'0000-00-00 00:00:00'", "'2026/09/01 10:00'", "dup",
	}
	tables := map[string]string{
		"agent_chat_conversations": chatdb.RunnerDB, "agent_turns": chatdb.ActivityDB, "agent_tool_calls": chatdb.ActivityDB,
		"agent_subagents": chatdb.ActivityDB, "agent_interruptions": chatdb.ActivityDB, "agent_choices": chatdb.ActivityDB,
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
		for _, legacyChat := range chats {
			checkDamagedChat(t, legacyChat, cleanB, damaged)
		}
	}
}

func checkDamagedChat(
	t *testing.T,
	legacyChat chat.Chat,
	cleanB []row.Row,
	damaged string,
) {
	t.Helper()
	res, err := convertNoPanic(t, legacyChat, damaged)
	if legacyChat.ChatID == "chat-a" {
		require.NoError(t, err, "%s: no single cell skips the chat", damaged)
		shown := slices.ContainsFunc(res.Rows, func(r row.Row) bool { return isUnreadableMarker(t, r) })
		require.True(t, shown || len(legacyChat.Unreadable) == 0, "%s: what was left out is shown", damaged)
		require.GreaterOrEqual(t, res.LeftOut, len(legacyChat.Unreadable), damaged)
		require.Equal(t, res.LeftOut > 0, shown, "%s: the marker counts every record left out", damaged)
		require.Len(t, res.Skipped, res.LeftOut, "%s: every record named as left out is counted", damaged)
	}
	if legacyChat.ChatID == "chat-b" {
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
	conn := ledgercorpus.Writable(t, path)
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
	conn := ledgercorpus.Writable(t, path)
	defer func() { require.NoError(t, conn.Close()) }()
	_, err := conn.ExecContext(t.Context(), "PRAGMA synchronous=OFF")
	require.NoError(t, err)
	_, err = conn.ExecContext(t.Context(), "UPDATE "+table+" SET "+column+" = "+v+
		" WHERE rowid = (SELECT min(rowid) FROM "+table+" WHERE chat_id = 'chat-a')")
	return err == nil
}

func convertNoPanic(
	t *testing.T,
	legacyChat chat.Chat,
	damaged string,
) (
	chatimport.Result,
	error,
) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("%s: chat %s: the conversion panicked: %v", damaged, legacyChat.ChatID, p)
		}
	}()
	return convert.Chat(legacyChat, ledgercorpus.Nobody)
}

func readLegacy(
	ctx context.Context,
	h home.Home,
) (
	out []chat.Chat,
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
		legacyChat, err := src.Load(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, legacyChat)
	}
	return out, nil
}

func Convert(
	t *testing.T,
	in chat.Chat,
	owner chatimport.Owner,
) chatimport.Result {
	t.Helper()
	res, err := convert.Chat(in, owner)
	require.NoError(t, err)
	return res
}
