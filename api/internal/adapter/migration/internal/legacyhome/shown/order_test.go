package shown_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/parent"
)

func TestArrange_RanksKindsAtOneOrderAsTheSidebarDoes(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "home", ProjectID: "p", Kind: legacy.KindHome},
			{ID: "main", ProjectID: "p", RepositoryID: "repo", IsDefault: true},
			{ID: "branch", ProjectID: "p", RepositoryID: "repo"},
		},
		Repos:   []legacy.Repository{{ID: "repo", ProjectID: "p"}},
		Folders: []tree.Folder{{ID: "shelf", HomeID: "home"}, {ID: "folder", RepositoryID: "repo"}},
		Nodes: []tree.Node{
			{ID: "repo"},
			{ID: "shelf"},
			{ID: "folder", ParentID: "repo"},
			{ID: "branch", ParentID: "repo"},
		},
		Chats: []tree.Chat{{ID: "loose", Workspace: "home"}, {ID: "onmain", Workspace: "main"}},
	}, nil)

	_, orders := placedAt(facts)

	assert.Equal(t, []int{0, 1, 2}, []int{orders["shelf"], orders["loose"], orders["repo"]}, "folder, thread, repo")
	assert.Equal(t, []int{0, 1, 2}, []int{orders["folder"], orders["branch"], orders["onmain"]}, "folder, branch, thread")
}

func TestArrange_RanksARepositoryThatWasNeverMoved(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{{ID: "home", ProjectID: "p", Kind: legacy.KindHome}},
		Repos:      []legacy.Repository{{ID: "repo", ProjectID: "p"}},
		Chats: []tree.Chat{
			{ID: "first", Workspace: "home"},
			{ID: "second", Workspace: "home", Placement: tree.Placement{Order: 1}},
		},
	}, nil)

	_, orders := placedAt(facts)

	assert.Equal(t, []int{0, 1, 2}, []int{orders["first"], orders["repo"], orders["second"]})
}

func TestArrange_PutsWhatHungFromAThreadDirectlyAfterIt(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "locked", ProjectID: "p", RepositoryID: "repo", Status: legacy.StatusLocked},
			{ID: "child", ProjectID: "p", RepositoryID: "repo", ParentID: "locked"},
		},
		Repos:   []legacy.Repository{{ID: "repo", ProjectID: "p"}},
		Folders: []tree.Folder{{ID: "kept", RepositoryID: "repo"}, {ID: "next", RepositoryID: "repo"}},
		Nodes: []tree.Node{
			{ID: "locked", ParentID: "repo"},
			{ID: "kept", ParentID: "nested"},
			{ID: "child", ParentID: "thread", Order: 1},
			{ID: "next", ParentID: "locked", Order: 1},
		},
		Chats: []tree.Chat{
			{ID: "thread", Workspace: "locked", Placement: tree.Placement{ParentID: "locked"}},
			{ID: "nested", Workspace: "locked", Placement: tree.Placement{ParentID: "thread"}},
		},
	}, nil)
	nodes := map[string]tree.Node{}
	for _, n := range facts.Nodes {
		nodes[n.ID] = n
	}
	for _, c := range facts.Chats {
		nodes[c.ID] = tree.Node{ID: c.ID, Kind: tree.KindChat, ParentID: c.Placement.ParentID, Order: c.Placement.Order}
	}

	_, flattened := parent.NewFolder(parent.Space{}, snapshot.Snapshot{}, nodes).Flattened("child", "")
	parents, orders := placedAt(facts)

	assert.Equal(t, "locked", parents["kept"])
	assert.Equal(t, []int{0, 1, 2, 3}, []int{orders["thread"], orders["kept"], flattened, orders["next"]})
}

func TestArrange_RanksFoldersThatWereNeverMoved(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "home", ProjectID: "p", Kind: legacy.KindHome},
			{ID: "branch", ProjectID: "p", RepositoryID: "repo"},
		},
		Repos:   []legacy.Repository{{ID: "repo", ProjectID: "p"}},
		Folders: []tree.Folder{{ID: "later", HomeID: "home"}, {ID: "early", HomeID: "home"}, {ID: "inner", RepositoryID: "repo"}},
		Nodes:   []tree.Node{{ID: "branch", ParentID: "gone"}, {ID: "inner", ParentID: "repo"}},
	}, nil)

	_, orders := placedAt(facts)

	assert.Equal(t, []int{0, 1, 2}, []int{orders["early"], orders["later"], orders["repo"]}, "the project root")
	assert.Equal(t, []int{0, 1}, []int{orders["inner"], orders["branch"]}, "the repository root")
}
