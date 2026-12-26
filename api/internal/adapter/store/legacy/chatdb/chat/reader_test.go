package chat_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
)

func firstRow(
	t *testing.T,
	cols int,
	values ...any,
) *sql.Rows {
	t.Helper()
	names := make([]string, cols)
	marks := make([]string, cols)
	for i := range names {
		names[i] = string(rune('a' + i))
		marks[i] = "?"
	}
	list := ""
	slots := ""
	for i := range names {
		if i > 0 {
			list += ", "
			slots += ", "
		}
		list += names[i]
		slots += marks[i]
	}
	db := ledgercorpus.Writable(t, filepath.Join(t.TempDir(), "r.db"), "CREATE TABLE t ("+list+")")
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	_, err := db.ExecContext(t.Context(), "INSERT INTO t VALUES ("+slots+")", values...)
	require.NoError(t, err)
	rows, err := db.QueryContext(t.Context(), "SELECT "+list+" FROM t")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rows.Close()) })
	require.True(t, rows.Next())
	require.NoError(t, rows.Err())
	return rows
}

func TestReader_ConversationKeepsRowAndNotesBadTimes(t *testing.T) {
	cases := map[string]struct {
		first       string
		wantPartial int
	}{
		"valid":   {"2024-01-01T00:00:00Z", 0},
		"garbled": {"yesterday", 1},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := chat.Reader{Chats: map[string]*chat.Chat{}, Value: keep, Reason: keep}

			cursor := firstRow(t, 5, "c1", "claude", "s1", tc.first, nil)
			require.NoError(t, cursor.Err())
			require.NoError(t, r.Conversation(cursor))

			legacyChat := r.Chats["c1"]
			require.Len(t, legacyChat.Conversations, 1)
			assert.Len(t, legacyChat.Partial, tc.wantPartial)
		})
	}
}

func TestReader_TurnRowsAreKeptOrSetAsideAsUnreadable(t *testing.T) {
	cases := map[string]struct {
		seq            string
		wantTurns      int
		wantUnreadable int
	}{
		"readable":   {"3", 1, 0},
		"unreadable": {"three", 0, 1},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := chat.Reader{Chats: map[string]*chat.Chat{}, Value: keep, Reason: keep}
			row := firstRow(t, 16, "t1", "c1", "user", "claude", "r1", "s1", "hi", "", "done", "", "", tc.seq, "1", "0", "2024-01-01T00:00:00Z", nil)
			require.NoError(t, row.Err())

			require.NoError(t, r.Turn(row))

			assert.Len(t, r.Chats["c1"].Turns, tc.wantTurns)
			assert.Len(t, r.Chats["c1"].Unreadable, tc.wantUnreadable)
		})
	}
}

func TestReader_JournalReadsPromptsInOrderAndFlagsBadOnes(t *testing.T) {
	chats := t.TempDir()
	dir := filepath.Join(chats, "c1", chatdb.PromptsDir)
	require.NoError(t, os.MkdirAll(dir, 0o700))
	files := map[string]string{
		"b.json":   `{"requestId":"b","createdAt":"2024-02-01T00:00:00Z"}`,
		"a.json":   `{"requestId":"a","createdAt":"2024-01-01T00:00:00Z"}`,
		"bad.json": `{"createdAt":"2024-01-01T00:00:00Z"}`,
		"x.txt":    `ignored`,
	}
	for name, body := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	r := chat.Reader{Chats: map[string]*chat.Chat{}, Value: keep, Reason: keep}

	require.NoError(t, r.Journal(chats, "c1"))

	legacyChat := r.Chats["c1"]
	require.Len(t, legacyChat.Prompts, 2)
	assert.Equal(t, "a", legacyChat.Prompts[0].RequestID)
	assert.Equal(t, "b", legacyChat.Prompts[1].RequestID)
	require.Len(t, legacyChat.Unreadable, 1)
	assert.Contains(t, legacyChat.Unreadable[0], "bad.json")
}

func TestReader_JournalWithoutDirectoryIsEmpty(t *testing.T) {
	r := chat.Reader{Chats: map[string]*chat.Chat{}, Value: keep, Reason: keep}

	require.NoError(t, r.Journal(t.TempDir(), "c1"))

	assert.Empty(t, r.Chats)
}

func keep(
	s string,
) string {
	return s
}
