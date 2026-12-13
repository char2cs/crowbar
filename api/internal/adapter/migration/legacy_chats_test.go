package migration

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func openChatStore(
	t *testing.T,
	statements ...string,
) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "agent_chat.db"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	for _, statement := range statements {
		_, err = db.ExecContext(t.Context(), statement)
		require.NoError(t, err)
	}
	return db
}

func TestReadLegacyChats(t *testing.T) {
	created := time.Date(2026, time.March, 1, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name       string
		statements []string
		want       []legacyChatRecord
		wantErr    string
	}{
		{
			name: "rows come back ordered by id with their json fields",
			statements: []string{
				"CREATE TABLE agent_chats_read (id TEXT PRIMARY KEY, data BLOB)",
				`INSERT INTO agent_chats_read VALUES ('c2', '{"id":"c2","type":"branch","workspaceId":"w1","createdAt":"2026-03-01T09:00:00Z"}')`,
				`INSERT INTO agent_chats_read VALUES ('c1', '{"id":"c1","type":"chat","workspaceId":"w1","ownsWorkspace":true}')`,
			},
			want: []legacyChatRecord{
				{ID: "c1", Type: "chat", WorkspaceRef: "w1", IsWorkspaceOwner: true},
				{ID: "c2", Type: legacyChatTypeLead, WorkspaceRef: "w1", CreatedAt: created},
			},
		},
		{
			name:       "a store without chats reads nothing",
			statements: []string{"CREATE TABLE agent_chats_read (id TEXT PRIMARY KEY, data BLOB)"},
		},
		{
			name: "a row that does not decode fails naming it",
			statements: []string{
				"CREATE TABLE agent_chats_read (id TEXT PRIMARY KEY, data BLOB)",
				"INSERT INTO agent_chats_read VALUES ('c9', 'nope')",
			},
			wantErr: "c9",
		},
		{
			name:    "a store missing the table fails",
			wantErr: "read chats",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readChatRecords(t, tt.statements)
			assertRead(t, tt.want, tt.wantErr, got, err)
		})
	}
}

func readChatRecords(
	t *testing.T,
	statements []string,
) (
	records []legacyChatRecord,
	err error,
) {
	t.Helper()
	chats, err := ReadLegacyChats(context.Background(), openChatStore(t, statements...))
	if err != nil {
		return nil, err
	}
	return chats.Chats(context.Background(), home.Home{})
}

func assertRead(
	t *testing.T,
	want []legacyChatRecord,
	wantErr string,
	got []legacyChatRecord,
	err error,
) {
	t.Helper()
	if wantErr != "" {
		assert.ErrorContains(t, err, wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, want, got)
}
