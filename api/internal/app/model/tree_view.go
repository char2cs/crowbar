package model

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type TreeView struct {
	Space   string           `json:"spaceId"`
	Folders []FolderView     `json:"folders"`
	Threads []TreeThreadView `json:"threads"`
}

func TreeViewOf(
	source folder.Tree,
	facts map[string]FolderFacts,
) TreeView {
	return TreeView{
		Space:   source.Space(),
		Folders: FolderViewsOf(source.Folders(), facts),
		Threads: treeThreadViews(source.Placements()),
	}
}

func treeThreadViews(
	placements map[domain.ThreadID]folder.Placement,
) (
	views []TreeThreadView,
) {
	views = make([]TreeThreadView, 0, len(placements))
	for thread, placement := range placements {
		views = append(views, TreeThreadViewOf(thread.String(), placement))
	}
	slices.SortFunc(views, compareTreeThreadViews)
	return views
}

func compareTreeThreadViews(
	a TreeThreadView,
	b TreeThreadView,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.Thread, b.Thread))
}
