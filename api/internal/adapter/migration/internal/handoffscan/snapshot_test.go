package handoffscan

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

func TestHandoffSnapshot_ServesTheSnapshotItWasMadeFrom(t *testing.T) {
	legacy := snapshot.Home{
		Projects:    []legacy.Project{{ID: "p1"}},
		Workspaces:  []legacy.Workspace{{ID: "w1"}},
		Repos:       []legacy.Repository{{ID: "r1"}},
		Chats:       []tree.Chat{{ID: "c1"}},
		UnreadChats: []string{"c2"},
		Nodes:       []tree.Node{{ID: "n1"}},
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
