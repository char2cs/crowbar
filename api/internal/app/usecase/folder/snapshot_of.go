package folder

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func snapshotOf(
	read structure.ReadSnapshot,
) Snapshot {
	sources := make([]domainfolder.Folder, 0, len(read.Folders))
	facts := make(map[string]model.FolderFacts, len(read.Folders))
	for _, shown := range read.Folders {
		sources = append(sources, shown.Folder)
		facts[shown.ID] = model.FolderFacts{
			Enabled:   shown.OwnerEnabled,
			WriteDeny: model.FolderWriteDenyView{Denied: shown.FileWrite.Denied, Reason: shown.FileWrite.Reason},
		}
	}
	return Snapshot{
		Rev:     read.Rev,
		Offsets: read.Offsets,
		Tree: model.TreeView{
			Space:   read.Space,
			Folders: model.FolderViewsOf(sources, facts),
			Threads: threadViews(read.Threads),
		},
	}
}

func threadViews(
	read []structure.ReadThread,
) (
	views []model.TreeThreadView,
) {
	views = make([]model.TreeThreadView, 0, len(read))
	for _, shown := range read {
		views = append(views, model.TreeThreadViewOf(shown.ID, shown.Placement))
	}
	slices.SortFunc(views, compareThreadViews)
	return views
}

func compareThreadViews(
	a model.TreeThreadView,
	b model.TreeThreadView,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.Thread, b.Thread))
}
