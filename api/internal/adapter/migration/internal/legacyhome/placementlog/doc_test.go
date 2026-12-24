package placementlog_test

import (
	"context"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/asynx"
	asynxstore "github.com/char2cs/asynx/store"
	"github.com/glebarez/sqlite"

	eventsqlite "github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome/placementlog"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

func TestLegacyChatDoc_TurnStateFromAnOlderSchemaDoesNotBlockReading(t *testing.T) {
	path := WriteLog(t, map[string][]ChatDoc{"c1": {
		{ID: "c1", Workspace: "w1"},
		{ID: "c1", Workspace: "w1", ParentID: "f1", Order: 3, Working: true, Ledger: 7},
	}})
	placements := placementlog.NewEvent(path, filepath.Join(t.TempDir(), "none.db"))

	chats, unread, err := placements.Chats(context.Background())

	require.NoError(t, err)
	assert.Empty(t, unread)
	assert.Equal(t, []tree.Chat{{ID: "c1", Workspace: "w1", Placement: tree.Placement{ParentID: "f1", Order: 3}}}, chats)
}

func TestEvent_ChatsFromADevelopHomeKeepTheirPlaceInTheTree(t *testing.T) {
	chatLog := writeRecorded(t, recordedChat, recordedChatHistory)
	treeLog := writeRecorded(t, recordedProject, recordedTreeHistory)

	chats, unread, err := placementlog.NewEvent(chatLog, treeLog).Chats(context.Background())

	require.NoError(t, err)
	assert.Empty(t, unread)
	assert.Equal(t, []tree.Chat{{
		ID:        recordedChat,
		Workspace: "2673f625-fc9e-4af0-880d-462adcc2092f",
		Placement: tree.Placement{ParentID: recordedParent},
	}}, chats)
}

func writeRecorded(
	t *testing.T,
	aggregate string,
	events []string,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "events.db")
	WriteLogAt(t, path, map[string][]ChatDoc{})
	db, err := sql.Open(sqlite.DriverName, path)
	require.NoError(t, err)
	for index, event := range events {
		_, err = db.ExecContext(t.Context(), "INSERT INTO events (aggregate_id, version, data) VALUES (?, ?, ?)", "events:"+aggregate, index+1, []byte(event))
		require.NoError(t, err)
	}
	require.NoError(t, db.Close())
	return path
}

type ChatDoc struct {
	ID        string `json:"id"`
	Workspace string `json:"workspaceId"`
	ParentID  string `json:"parentId,omitempty"`
	Order     int    `json:"order"`
	Working   bool   `json:"working"`
	Ledger    int    `json:"ledgerCursor"`
}

func WriteLog[T any](
	t *testing.T,
	histories map[string][]T,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "events.db")
	WriteLogAt(t, path, histories)
	return path
}

func WriteLogAt[T any](
	t *testing.T,
	path string,
	histories map[string][]T,
) {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), location.StoreDirMode))
	log, err := eventsqlite.NewEventStore(path)
	require.NoError(t, err)
	ax, err := asynx.New[T]().WithEventStore(log).WithSnapshotStore(asynxstore.NewSnapshots()).
		WithSchemaVersion(1).Build()
	require.NoError(t, err)
	for id, history := range histories {
		for _, doc := range history {
			_, err = ax.SendWait(ctx, write[T]{id: id, doc: doc})
			require.NoError(t, err)
		}
	}
	require.NoError(t, ax.Shutdown(ctx))
	closer, ok := log.(io.Closer)
	require.True(t, ok)
	require.NoError(t, closer.Close())
}

type write[T any] struct {
	id  string
	doc T
}

func (w write[T]) AggregateID() string { return w.id }

func (w write[T]) EventName() string { return "legacy.written" }

func (w write[T]) ShouldSnapshot() bool { return false }

func (w write[T]) Validate(*T) error { return nil }

func (w write[T]) EmitEvent(*T) T { return w.doc }
