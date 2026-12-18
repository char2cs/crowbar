package handoffscan

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

func TestHandoffSnapshot_ServesTheSnapshotItWasMadeFrom(t *testing.T) {
	legacy := snapshotpkg.Home{
		Projects:    []workspace.Project{{ID: "p1"}},
		Workspaces:  []workspace.Workspace{{ID: "w1"}},
		Repos:       []workspace.Repository{{ID: "r1"}},
		Chats:       []chat.Chat{{ID: "c1"}},
		UnreadChats: []string{"c2"},
		Nodes:       []node.Node{{ID: "n1"}},
	}
	snapshot := Snapshot{Home: legacy}

	projects, projectsErr := snapshot.Projects(t.Context())
	workspaces, workspacesErr := snapshot.Workspaces(t.Context())
	repos, reposErr := snapshot.Repos(t.Context())
	chats, unread, chatsErr := snapshot.Chats(t.Context())
	nodes, nodesErr := snapshot.Nodes(t.Context())

	require.NoError(t, projectsErr)
	require.NoError(t, workspacesErr)
	require.NoError(t, reposErr)
	require.NoError(t, chatsErr)
	require.NoError(t, nodesErr)
	assert.Equal(t, legacy.Projects, projects)
	assert.Equal(t, legacy.Workspaces, workspaces)
	assert.Equal(t, legacy.Repos, repos)
	assert.Equal(t, legacy.Chats, chats)
	assert.Equal(t, legacy.UnreadChats, unread)
	assert.Equal(t, legacy.Nodes, nodes)
}
