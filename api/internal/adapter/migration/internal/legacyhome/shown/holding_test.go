package shown_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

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
		above string,
	) tree.Chat {
		return tree.Chat{ID: id, Workspace: workspace, Placement: tree.Placement{ParentID: above}}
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
