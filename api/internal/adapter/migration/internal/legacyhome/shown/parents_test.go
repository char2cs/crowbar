package shown_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/parent"
)

func TestArrange_KeepsEveryRowWhereTheSidebarShowedIt(t *testing.T) {
	t.Parallel()
	parents := map[string]string{}
	for _, n := range arranged().Nodes {
		parents[n.ID] = n.ParentID
	}
	tests := []struct {
		name string
		id   string
		want string
	}{
		{"a folder inside a locked branch", "inlocked", "locked"},
		{"a folder inside a branch", "inwork", "work"},
		{"a folder inside another folder", "deep", "inlocked"},
		{"a branch inside a folder of its parent branch", "filed", "inlocked"},
		{"a branch filed away from its parent branch stays under it", "stray", "locked"},
		{"a folder that holds a repo", "repo", "shelf"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, parents[tt.id], tt.name)
	}
}

func TestArrange_NumbersAThreadOfAnOwnerWithTheRowsBesideIt(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "home", ProjectID: "p", Kind: legacy.KindHome},
			{ID: "main", ProjectID: "p", RepositoryID: "repo", IsDefault: true},
			{ID: "branch", ProjectID: "p", RepositoryID: "repo"},
			{ID: "child", ProjectID: "p", RepositoryID: "repo", ParentID: "branch"},
		},
		Repos: []legacy.Repository{{ID: "repo", ProjectID: "p"}},
		Nodes: []tree.Node{
			{ID: "branch", ParentID: "repo"},
			{ID: "child", ParentID: "branch", Order: 1},
		},
		Chats: []tree.Chat{
			{ID: "branchowner", Workspace: "branch"},
			{ID: "childowner", Workspace: "child", Placement: tree.Placement{Order: 1}},
			{ID: "mainowner", Workspace: "main"},
			{ID: "homeowner", Workspace: "home"},
			{ID: "underbranch", Workspace: "branch", Placement: tree.Placement{ParentID: "branchowner"}},
			{ID: "undermain", Workspace: "main", Placement: tree.Placement{ParentID: "mainowner", Order: 2}},
			{ID: "underhome", Workspace: "home", Placement: tree.Placement{ParentID: "homeowner", Order: 2}},
			{ID: "athome", Workspace: "home", Placement: tree.Placement{Order: 3}},
		},
	}, map[string]string{
		"branchowner": "branch",
		"childowner":  "child",
		"mainowner":   "main",
		"homeowner":   "home",
	})

	parents, orders := placedAt(facts)

	assert.Equal(t, "branch", parents["underbranch"])
	assert.Equal(t, []int{0, 1}, []int{orders["underbranch"], orders["child"]}, "inside the branch")
	assert.Equal(t, []int{0, 1}, []int{orders["branch"], orders["undermain"]}, "at the repository root")
	assert.Equal(t, []int{1, 2}, []int{orders["underhome"], orders["athome"]}, "after the repository at the project root")
}

func TestArrange_PutsABranchRightAfterTheThreadItWasFiledUnder(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "locked", ProjectID: "p", RepositoryID: "repo", Status: legacy.StatusLocked},
			{ID: "child", ProjectID: "p", RepositoryID: "repo", ParentID: "locked"},
		},
		Repos: []legacy.Repository{{ID: "repo", ProjectID: "p"}},
		Nodes: []tree.Node{{ID: "locked", ParentID: "repo"}, {ID: "child", ParentID: "nested"}},
		Chats: []tree.Chat{
			{ID: "owner", Workspace: "locked"},
			{ID: "nested", Workspace: "locked", Placement: tree.Placement{ParentID: "owner"}},
		},
	}, map[string]string{"owner": "locked"})
	nodes := map[string]tree.Node{}
	for _, n := range facts.Nodes {
		nodes[n.ID] = n
	}
	for _, c := range facts.Chats {
		nodes[c.ID] = tree.Node{ID: c.ID, Kind: tree.KindChat, ParentID: c.Placement.ParentID, Order: c.Placement.Order}
	}

	_, order := parent.NewFolder(parent.Space{}, snapshot.Snapshot{}, nodes).Flattened("child", "")

	assert.Equal(t, nodes["nested"].Order+1, order)
}
