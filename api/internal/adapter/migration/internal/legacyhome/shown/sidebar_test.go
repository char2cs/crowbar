package shown_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome/shown"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

func sidebarHome() snapshot.Home {
	node := func(
		id string,
		parent string,
		order int,
	) tree.Node {
		return tree.Node{ID: id, ParentID: parent, Order: order}
	}
	chat := func(
		id string,
		workspace string,
		parent string,
		order int,
	) tree.Chat {
		return tree.Chat{ID: id, Workspace: workspace, Placement: tree.Placement{ParentID: parent, Order: order}}
	}
	return snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "home", ProjectID: "p", Kind: legacy.KindHome},
			{ID: "locked", ProjectID: "p", RepositoryID: "repo", Status: legacy.StatusLocked},
			{ID: "work", ProjectID: "p", RepositoryID: "repo", ParentID: "locked"},
			{ID: "filed", ProjectID: "p", RepositoryID: "repo", ParentID: "locked"},
			{ID: "stray", ProjectID: "p", RepositoryID: "repo", ParentID: "locked"},
		},
		Repos: []legacy.Repository{{ID: "repo", ProjectID: "p"}},
		Folders: []tree.Folder{
			{ID: "shelf", HomeID: "home"},
			{ID: "top", RepositoryID: "repo"},
			{ID: "inlocked", RepositoryID: "repo"},
			{ID: "inwork", RepositoryID: "repo"},
			{ID: "deep", RepositoryID: "repo"},
			{ID: "widowed", RepositoryID: "repo"},
		},
		Nodes: []tree.Node{
			node("shelf", "", 0),
			node("repo", "shelf", 4),
			node("top", "repo", 9),
			node("locked", "repo", 3),
			node("work", "locked", 0),
			node("filed", "locked", 0),
			node("stray", "locked", 0),
			node("inlocked", "lockedowner", 2),
			node("inwork", "workowner", 0),
			node("deep", "inlocked", 0),
			node("widowed", "gone", 1),
		},
		Chats: []tree.Chat{
			chat("lockedowner", "locked", "", 0),
			chat("workowner", "work", "", 5),
			chat("filedowner", "filed", "inlocked", 3),
			chat("strayowner", "stray", "top", 0),
			chat("sub", "locked", "inlocked", 7),
			chat("orphan", "locked", "gone", 1),
		},
	}
}

func arranged() snapshot.Home {
	facts := sidebarHome()
	records := []legacy.ChatRecord{}
	for _, id := range []string{"lockedowner", "workowner", "filedowner", "strayowner"} {
		records = append(records, legacy.ChatRecord{ID: id, IsWorkspaceOwner: true})
	}
	shown.Arrange(&facts, records, map[string]string{
		"lockedowner": "locked",
		"workowner":   "work",
		"filedowner":  "filed",
		"strayowner":  "stray",
	})
	return facts
}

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

func TestArrange_NumbersEachLevelInTheOrderShown(t *testing.T) {
	t.Parallel()
	facts := arranged()
	orders := map[string]int{}
	for _, n := range facts.Nodes {
		orders[n.ID] = n.Order
	}
	parents := map[string]string{}
	for _, c := range facts.Chats {
		orders[c.ID], parents[c.ID] = c.Placement.Order, c.Placement.ParentID
	}

	assert.Equal(t, []int{0, 1, 2}, []int{orders["widowed"], orders["locked"], orders["top"]}, "the repo level")
	assert.Equal(t, []int{1, 2}, []int{orders["filed"], orders["sub"]}, "a folder with a branch and a thread")
	assert.Equal(t, "inlocked", parents["sub"], "a thread inside a folder")
}
