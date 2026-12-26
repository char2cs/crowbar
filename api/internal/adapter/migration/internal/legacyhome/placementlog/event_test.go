package placementlog

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/asynx"
	asynxstore "github.com/char2cs/asynx/store"

	eventsqlite "github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

func TestLegacyEventPlacements_Chats(t *testing.T) {
	tests := []struct {
		name string
		docs map[string][]ChatDoc
		want []tree.Chat
	}{
		{
			name: "latest placement wins",
			docs: map[string][]ChatDoc{"c1": {
				{ID: "c1", Workspace: "w1"},
				{ID: "c1", Workspace: "w1", ParentID: "f1", Order: 2},
			}},
			want: []tree.Chat{{ID: "c1", Workspace: "w1", Placement: tree.Placement{ParentID: "f1", Order: 2}}},
		},
		{
			name: "no history",
			docs: map[string][]ChatDoc{},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			placements := NewEvent(WriteLog(t, tt.docs), filepath.Join(t.TempDir(), "none.db"))

			got, unread, err := placements.Chats(context.Background())

			require.NoError(t, err)
			assert.Empty(t, unread)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLegacyEventPlacements_NodesAndFolders(t *testing.T) {
	docs := map[string][]tree.Tree{
		"p2": {{ProjectID: "p2", Nodes: map[string]tree.Node{"r1": {ID: "r1", Kind: tree.KindRepo}}}},
		"p1": {{
			ProjectID: "p1",
			Nodes: map[string]tree.Node{
				"f1": {ID: "f1", Kind: tree.KindFolder},
				"w1": {ID: "w1", Kind: tree.KindWorkspace, ParentID: "f1", Order: 1},
			},
			Folders: map[string]tree.Folder{"f1": {ID: "f1", Name: "Docs", RepositoryID: "r1"}},
		}},
	}
	placements := NewEvent(filepath.Join(t.TempDir(), "none.db"), WriteLog(t, docs))

	nodes, nodeErr := placements.Nodes(context.Background())
	folders, folderErr := placements.Folders(context.Background())

	require.NoError(t, nodeErr)
	require.NoError(t, folderErr)
	assert.Equal(t, []tree.Node{
		{ID: "f1", Kind: tree.KindFolder},
		{ID: "r1", Kind: tree.KindRepo},
		{ID: "w1", Kind: tree.KindWorkspace, ParentID: "f1", Order: 1},
	}, nodes)
	assert.Equal(t, []tree.Folder{{ID: "f1", Name: "Docs", RepositoryID: "r1"}}, folders)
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
