package migration_test

import (
	"context"
	"io"
	"path/filepath"
	"testing"

	"github.com/char2cs/asynx"
	asynxstore "github.com/char2cs/asynx/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	eventsqlite "github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type nodeDoc struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
}

type chatDoc struct {
	ID        string `json:"id"`
	Workspace string `json:"workspaceId"`
	ParentID  string `json:"parentId,omitempty"`
	Order     int    `json:"order"`
	Working   bool   `json:"working"`
	Ledger    int    `json:"ledgerCursor"`
}

type write[T any] struct {
	id  string
	doc T
}

func (w write[T]) AggregateID() string  { return w.id }
func (w write[T]) EventName() string    { return "legacy.written" }
func (w write[T]) ShouldSnapshot() bool { return false }
func (w write[T]) Validate(*T) error    { return nil }
func (w write[T]) EmitEvent(*T) T       { return w.doc }

func writeLog[T any](
	t *testing.T,
	histories map[string][]T,
) (
	path string,
) {
	t.Helper()
	ctx := context.Background()
	path = filepath.Join(t.TempDir(), "events.db")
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
	return path
}

func TestLegacyEventPlacements_Chats(t *testing.T) {
	tests := []struct {
		name string
		docs map[string][]chatDoc
		want []migration.LegacyChat
	}{
		{
			name: "latest placement wins",
			docs: map[string][]chatDoc{"c1": {
				{ID: "c1", Workspace: "w1"},
				{ID: "c1", Workspace: "w1", ParentID: "f1", Order: 2},
			}},
			want: []migration.LegacyChat{{ID: "c1", Workspace: "w1", Placement: tree.Placement{ParentID: "f1", Order: 2}}},
		},
		{
			name: "no history",
			docs: map[string][]chatDoc{},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			placements := migration.NewLegacyEventPlacements(writeLog(t, tt.docs), filepath.Join(t.TempDir(), "none.db"))

			got, unread, err := placements.Chats(context.Background())

			require.NoError(t, err)
			assert.Empty(t, unread)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLegacyEventPlacements_Nodes(t *testing.T) {
	tests := []struct {
		name string
		docs map[string][]nodeDoc
		want []tree.Node
	}{
		{
			name: "reads every kind",
			docs: map[string][]nodeDoc{
				"f1": {{ID: "f1", Kind: "folder"}},
				"w1": {{ID: "w1", Kind: "workspace", ParentID: "f1", Order: 1}},
			},
			want: []tree.Node{
				{ID: "f1", Kind: tree.KindFolder},
				{ID: "w1", Kind: tree.KindWorkspace, ParentID: "f1", Order: 1},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			placements := migration.NewLegacyEventPlacements(filepath.Join(t.TempDir(), "none.db"), writeLog(t, tt.docs))

			got, err := placements.Nodes(context.Background())

			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, got)
		})
	}
}

func TestLegacyEventPlacements_AnUnknownNodeKindFailsNamingTheNode(t *testing.T) {
	path := writeLog(t, map[string][]nodeDoc{"x": {{ID: "x", Kind: "mystery"}}})
	placements := migration.NewLegacyEventPlacements(filepath.Join(t.TempDir(), "none.db"), path)

	_, err := placements.Nodes(context.Background())

	require.ErrorContains(t, err, "node x")
}
