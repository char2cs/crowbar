package placements

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/placementsfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
)

func TestLegacyEventPlacements_Chats(t *testing.T) {
	tests := []struct {
		name string
		docs map[string][]placementsfix.ChatDoc
		want []chat.Chat
	}{
		{
			name: "latest placement wins",
			docs: map[string][]placementsfix.ChatDoc{"c1": {
				{ID: "c1", Workspace: "w1"},
				{ID: "c1", Workspace: "w1", ParentID: "f1", Order: 2},
			}},
			want: []chat.Chat{{ID: "c1", Workspace: "w1", Placement: node.Placement{ParentID: "f1", Order: 2}}},
		},
		{
			name: "no history",
			docs: map[string][]placementsfix.ChatDoc{},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			placements := NewEvent(placementsfix.WriteLog(t, tt.docs), filepath.Join(t.TempDir(), "none.db"))

			got, unread, err := placements.Chats(context.Background())

			require.NoError(t, err)
			assert.Empty(t, unread)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLegacyEventPlacements_NodesAndFolders(t *testing.T) {
	docs := map[string][]node.Tree{
		"p2": {{ProjectID: "p2", Nodes: map[string]node.Node{"r1": {ID: "r1", Kind: node.KindRepo}}}},
		"p1": {{
			ProjectID: "p1",
			Nodes: map[string]node.Node{
				"f1": {ID: "f1", Kind: node.KindFolder},
				"w1": {ID: "w1", Kind: node.KindWorkspace, ParentID: "f1", Order: 1},
			},
			Folders: map[string]node.Folder{"f1": {ID: "f1", Name: "Docs", RepositoryID: "r1"}},
		}},
	}
	placements := NewEvent(filepath.Join(t.TempDir(), "none.db"), placementsfix.WriteLog(t, docs))

	nodes, nodeErr := placements.Nodes(context.Background())
	folders, folderErr := placements.Folders(context.Background())

	require.NoError(t, nodeErr)
	require.NoError(t, folderErr)
	assert.Equal(t, []node.Node{
		{ID: "f1", Kind: node.KindFolder},
		{ID: "r1", Kind: node.KindRepo},
		{ID: "w1", Kind: node.KindWorkspace, ParentID: "f1", Order: 1},
	}, nodes)
	assert.Equal(t, []node.Folder{{ID: "f1", Name: "Docs", RepositoryID: "r1"}}, folders)
}
