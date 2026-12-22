package spacecorpus

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

const (
	avatarVersion3 = 3
	order2         = 2
	order3         = 3
	order4         = 4
	order7         = 7
)

func SpacesHome() snapshot.Home {
	return snapshot.Home{
		Projects: []legacy.Project{
			{ID: "p1", Name: "Alpha", Path: "/code/p1", Order: 0, AvatarEmoji: "🚀"},
			{ID: "p2", Name: "Beta", Path: "/code/p2", Order: 1, AvatarHasIcon: true, AvatarVersion: avatarVersion3},
		},
		Workspaces: []legacy.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: legacy.KindHome},
			{ID: "home2", ProjectID: "p2", Kind: legacy.KindHome},
		},
		Repos: []legacy.Repository{
			{ID: "r1", ProjectID: "p1", Name: "inside", Path: "/code/p1/inside"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
		},
		Nodes: []tree.Node{
			{ID: "r1", Kind: tree.KindRepo, ParentID: "f1", Order: 0},
			{ID: "r2", Kind: tree.KindRepo, Order: 1},
			{ID: "f1", Kind: tree.KindFolder, Order: order4},
			{ID: "f2", Kind: tree.KindFolder, ParentID: "f1", Order: order2},
			{ID: "f3", Kind: tree.KindFolder, ParentID: "r2", Order: 0},
			{ID: "f4", Kind: tree.KindFolder, ParentID: "gone", Order: order7},
			{ID: "w1", Kind: tree.Kind("whiteboard"), ParentID: "f1", Name: "Board", Order: order3},
		},
		Folders: []tree.Folder{
			{ID: "f1", Name: "Docs", HomeID: "home1"},
			{ID: "f2", Name: "Specs", HomeID: "home1"},
			{ID: "f3", Name: "Notes", RepositoryID: "r2"},
			{ID: "f4", Name: "Strays", HomeID: "home2"},
		},
	}
}
