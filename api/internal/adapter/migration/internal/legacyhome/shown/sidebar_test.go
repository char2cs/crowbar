package shown_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome/shown"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/parent"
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

func placedAt(
	facts snapshot.Home,
) (
	parents map[string]string,
	orders map[string]int,
) {
	parents, orders = map[string]string{}, map[string]int{}
	for _, n := range facts.Nodes {
		parents[n.ID], orders[n.ID] = n.ParentID, n.Order
	}
	for _, c := range facts.Chats {
		parents[c.ID], orders[c.ID] = c.Placement.ParentID, c.Placement.Order
	}
	return parents, orders
}

func arrange(
	facts snapshot.Home,
	owners map[string]string,
) snapshot.Home {
	records := []legacy.ChatRecord{}
	for id, workspace := range owners {
		records = append(records, legacy.ChatRecord{ID: id, WorkspaceRef: workspace, IsWorkspaceOwner: true})
	}
	owned := map[string]string{}
	for id, workspace := range owners {
		if workspace != "home" {
			owned[id] = workspace
		}
	}
	shown.Arrange(&facts, records, owned)
	return facts
}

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

func TestArrange_LeavesNoRowUnderADeletedRowOrAnotherRepository(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "gone", ProjectID: "p", RepositoryID: "repo", Status: legacy.StatusDeleted},
			{ID: "other", ProjectID: "p", RepositoryID: "second"},
			{ID: "a", ProjectID: "p", RepositoryID: "repo"},
			{ID: "b", ProjectID: "p", RepositoryID: "repo"},
		},
		Repos:   []legacy.Repository{{ID: "repo", ProjectID: "p"}, {ID: "second", ProjectID: "p"}},
		Folders: []tree.Folder{{ID: "foreign", RepositoryID: "second"}, {ID: "lost", RepositoryID: "repo"}},
		Nodes: []tree.Node{
			{ID: "a", ParentID: "gone"},
			{ID: "b", ParentID: "foreign"},
			{ID: "other", ParentID: "second"},
			{ID: "foreign", ParentID: "second"},
			{ID: "lost", ParentID: "other"},
		},
		Chats: []tree.Chat{{ID: "thread", Workspace: "a", Placement: tree.Placement{ParentID: "foreign"}}},
	}, nil)

	parents, _ := placedAt(facts)

	assert.Equal(t, []string{"repo", "repo", "repo", ""}, []string{parents["a"], parents["b"], parents["lost"], parents["thread"]})
}

func TestArrange_FindsTheCheckoutOfAChatThroughItsParents(t *testing.T) {
	t.Parallel()
	under := func(
		id string,
		workspace string,
		parent string,
	) tree.Chat {
		return tree.Chat{ID: id, Workspace: workspace, Placement: tree.Placement{ParentID: parent}}
	}
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{{ID: "b", ProjectID: "p", RepositoryID: "repo"}},
		Repos:      []legacy.Repository{{ID: "repo", ProjectID: "p"}},
		Folders:    []tree.Folder{{ID: "f", RepositoryID: "repo"}},
		Nodes:      []tree.Node{{ID: "b", ParentID: "repo"}, {ID: "f", ParentID: "repo"}},
		Chats: []tree.Chat{
			under("thread", "b", "b"),
			under("sub", "", "thread"),
			under("filed", "", "f"),
			under("onbranch", "", "b"),
			under("deep", "", "sub"),
			under("back", "b", "deep"),
			under("loop", "", "pool"),
			under("pool", "", "loop"),
		},
	}, nil)

	parents, _ := placedAt(facts)

	assert.Equal(t,
		[]string{"thread", "f", "b", "sub", "deep", "", ""},
		[]string{parents["sub"], parents["filed"], parents["onbranch"], parents["deep"], parents["back"], parents["loop"], parents["pool"]},
	)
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

func TestArrange_RanksALooseFolderInItsHome(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{{ID: "home", ProjectID: "p", Kind: legacy.KindHome}},
		Folders:    []tree.Folder{{ID: "loose"}},
		Nodes:      []tree.Node{{ID: "loose"}},
		Chats:      []tree.Chat{{ID: "thread", Workspace: "home"}},
	}, nil)

	_, orders := placedAt(facts)

	assert.Equal(t, []int{0, 1}, []int{orders["loose"], orders["thread"]})
}

func TestArrange_KeepsAChatWithNoCheckoutInItsRepository(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{{ID: "main", ProjectID: "p", RepositoryID: "repo", IsDefault: true}},
		Repos:      []legacy.Repository{{ID: "repo", ProjectID: "p"}},
		Chats: []tree.Chat{
			{ID: "mainowner", Workspace: "main"},
			{ID: "underowner", Placement: tree.Placement{ParentID: "mainowner"}},
			{ID: "onrepo", Placement: tree.Placement{ParentID: "repo"}},
		},
	}, map[string]string{"mainowner": "main"})

	for _, c := range facts.Chats[1:] {
		assert.Equal(t, []string{"main", ""}, []string{c.Workspace, c.Placement.ParentID}, c.ID)
	}
}

func TestArrange_AdoptsALooseFolderIntoTheSameHomeEveryTime(t *testing.T) {
	t.Parallel()
	for range 64 {
		facts := arrange(snapshot.Home{
			Workspaces: []legacy.Workspace{
				{ID: "second", ProjectID: "b", Kind: legacy.KindHome},
				{ID: "first", ProjectID: "a", Kind: legacy.KindHome},
			},
			Folders: []tree.Folder{{ID: "loose"}},
			Nodes:   []tree.Node{{ID: "loose"}},
			Chats:   []tree.Chat{{ID: "thread", Workspace: "first"}},
		}, nil)

		_, orders := placedAt(facts)

		require.Equal(t, []int{0, 1}, []int{orders["loose"], orders["thread"]})
	}
}

func TestArrange_LeavesNoRowInALoopOfParents(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{{ID: "home", ProjectID: "p", Kind: legacy.KindHome}},
		Folders:    []tree.Folder{{ID: "shelf", HomeID: "home"}},
		Nodes:      []tree.Node{{ID: "shelf", ParentID: "filed"}},
		Chats: []tree.Chat{
			{ID: "filed", Workspace: "home", Placement: tree.Placement{ParentID: "shelf"}},
			{ID: "one", Placement: tree.Placement{ParentID: "two"}},
			{ID: "two", Workspace: "home", Placement: tree.Placement{ParentID: "one"}},
		},
	}, nil)

	parents, _ := placedAt(facts)

	assert.Equal(t, []string{"", "", "", ""}, []string{parents["shelf"], parents["filed"], parents["one"], parents["two"]})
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
