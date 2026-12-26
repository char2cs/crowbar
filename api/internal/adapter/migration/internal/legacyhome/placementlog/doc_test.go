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
	chatLog := writeRecorded(t, recordedChat, recordedChatHistory())
	treeLog := writeRecorded(t, recordedProject, recordedTreeHistory())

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

const (
	recordedChat    = "2f2dfa98-91ac-4e6b-8f97-e20fb01c0f99"
	recordedProject = "5c1b6f61-e4ef-413b-b5e2-7c6731720ce2"
	recordedParent  = "ad03824f-3840-42a1-95b3-0bca1c366396"
)

func recordedChatHistory() []string {
	return []string{
		`{"id":"98dde1f5-1f6d-44ac-8da4-3bbac218a6cf","event_name":"agentchat.created.2f2dfa98-91ac-4e6b-8f97-e20fb01c0f99","version":1,"schema_version":2,"occurred_at":"2026-12-24T16:28:46.044850342Z","patches":[{"value":"2026-12-24T16:28:46.04469411Z","op":"replace","path":"/createdAt"},{"value":"2f2dfa98-91ac-4e6b-8f97-e20fb01c0f99","op":"replace","path":"/id"},{"value":"claude","op":"add","path":"/providerId"},{"value":"chat","op":"replace","path":"/type"}]}`,
		`{"id":"fbe9f9fd-47d8-4dbc-9c79-2a9c0949353c","event_name":"agentchat.permission_level_set.2f2dfa98-91ac-4e6b-8f97-e20fb01c0f99","version":2,"schema_version":2,"occurred_at":"2026-12-24T16:28:46.046532366Z","patches":[{"value":"full-auto","op":"add","path":"/permissionLevel"}]}`,
		`{"id":"ce80c9da-0752-499e-a3fc-75deeda6252e","event_name":"agentchat.workspace_set.2f2dfa98-91ac-4e6b-8f97-e20fb01c0f99","version":3,"schema_version":2,"occurred_at":"2026-12-24T16:28:46.131078075Z","patches":[{"value":true,"op":"add","path":"/ownsWorkspace"},{"value":"2673f625-fc9e-4af0-880d-462adcc2092f","op":"replace","path":"/workspaceId"}]}`,
		`{"id":"dedf56fa-033b-49b3-8c96-b065408064c5","event_name":"agentchat.title_set.2f2dfa98-91ac-4e6b-8f97-e20fb01c0f99","version":4,"schema_version":2,"occurred_at":"2026-12-24T16:28:48.171151798Z","patches":[{"value":"Own worktree chat","op":"replace","path":"/title"},{"value":true,"op":"replace","path":"/titleLocked"}]}`,
	}
}

func recordedTreeHistory() []string {
	return []string{
		`{"id":"a79dc897-7d6d-4df9-85c3-1c65e4281ab4","event_name":"tree.put.5c1b6f61-e4ef-413b-b5e2-7c6731720ce2","version":1,"schema_version":1,"occurred_at":"2026-12-24T16:24:16.562167477Z","patches":[{"value":{},"op":"replace","path":"/chats"},{"value":{},"op":"replace","path":"/folders"},{"value":{"460c849b-9102-5b3b-94b5-20afdbb43421":{"id":"460c849b-9102-5b3b-94b5-20afdbb43421","kind":"workspace","order":0}},"op":"replace","path":"/nodes"},{"value":"5c1b6f61-e4ef-413b-b5e2-7c6731720ce2","op":"replace","path":"/projectId"}]}`,
		`{"id":"893c58f4-27c4-45aa-a55d-60591acdc3f7","event_name":"tree.given.5c1b6f61-e4ef-413b-b5e2-7c6731720ce2","version":2,"schema_version":1,"occurred_at":"2026-12-24T16:24:16.563453011Z","patches":[{"value":{"order":0},"op":"add","path":"/chats/3558f87c-90b2-45a0-bd93-88bce16ea502"}]}`,
		`{"id":"1bfd20bb-06da-4ed9-9a59-7acc0f6db88c","event_name":"tree.put.5c1b6f61-e4ef-413b-b5e2-7c6731720ce2","version":3,"schema_version":1,"occurred_at":"2026-12-24T16:28:46.067404321Z","patches":[{"value":{"id":"2f2dfa98-91ac-4e6b-8f97-e20fb01c0f99","kind":"chat","order":0,"parentId":"ad03824f-3840-42a1-95b3-0bca1c366396"},"op":"add","path":"/nodes/2f2dfa98-91ac-4e6b-8f97-e20fb01c0f99"}]}`,
		`{"id":"14469399-ea9d-4b5a-ba42-489fddad7f8e","event_name":"tree.chat_put.5c1b6f61-e4ef-413b-b5e2-7c6731720ce2","version":4,"schema_version":1,"occurred_at":"2026-12-24T16:28:46.071341783Z","patches":[{"value":{"order":0,"parentId":"ad03824f-3840-42a1-95b3-0bca1c366396"},"op":"add","path":"/chats/2f2dfa98-91ac-4e6b-8f97-e20fb01c0f99"}]}`,
	}
}
