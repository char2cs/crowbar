package shown_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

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

func TestArrange_AdoptsALooseFolderFiledUnderAHomeOwnerIntoThatHome(t *testing.T) {
	t.Parallel()
	facts := arrange(snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "first", ProjectID: "a", Kind: legacy.KindHome},
			{ID: "home", ProjectID: "b", Kind: legacy.KindHome},
		},
		Folders: []tree.Folder{{ID: "loose"}},
		Nodes:   []tree.Node{{ID: "loose", ParentID: "owner"}},
		Chats:   []tree.Chat{{ID: "owner", Workspace: "home"}},
	}, map[string]string{"owner": "home"})

	assert.Equal(t, "home", facts.Folders[0].HomeID)
}
