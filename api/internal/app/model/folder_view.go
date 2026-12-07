package model

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type FolderView struct {
	ID        string              `json:"id"`
	Space     string              `json:"spaceId"`
	Parent    string              `json:"parentId,omitempty"`
	Order     int                 `json:"order"`
	Owner     string              `json:"owner"`
	OwnerKey  string              `json:"ownerKey,omitempty"`
	Path      string              `json:"path,omitempty"`
	Style     FolderStyleView     `json:"style"`
	State     FolderStateView     `json:"state"`
	ForThread string              `json:"forThread,omitempty"`
	Detached  bool                `json:"detached,omitempty"`
	Rev       uint64              `json:"rev"`
	Enabled   bool                `json:"enabled"`
	WriteDeny FolderWriteDenyView `json:"writeDeny"`
}

func FolderViewOf(
	source folder.Folder,
	facts FolderFacts,
) FolderView {
	return FolderView{
		ID:        source.ID,
		Space:     source.Space,
		Parent:    source.Parent,
		Order:     source.Order,
		Owner:     source.Owner().String(),
		OwnerKey:  source.OwnerKey,
		Path:      source.Path,
		Style:     FolderStyleViewOf(source.Style),
		State:     FolderStateViewOf(source.State),
		ForThread: source.ForThread().String(),
		Detached:  source.Detached,
		Rev:       source.Rev,
		Enabled:   source.Owner().IsUser() || facts.Enabled,
		WriteDeny: facts.WriteDeny,
	}
}

func FolderViewsOf(
	sources []folder.Folder,
	facts map[string]FolderFacts,
) (
	views []FolderView,
) {
	views = make([]FolderView, 0, len(sources))
	for _, source := range sources {
		views = append(views, FolderViewOf(source, facts[source.ID]))
	}
	slices.SortFunc(views, compareFolderViews)
	return views
}

func compareFolderViews(
	a FolderView,
	b FolderView,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.ID, b.ID))
}
