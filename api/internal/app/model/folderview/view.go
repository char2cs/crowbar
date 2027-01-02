package folderview

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type View struct {
	ID           string        `json:"id"`
	Space        string        `json:"spaceId"`
	Parent       string        `json:"parentId,omitempty"`
	ParentThread string        `json:"parentThreadId,omitempty"`
	Order        int           `json:"order"`
	Owner        string        `json:"owner"`
	OwnerKey     string        `json:"ownerKey,omitempty"`
	Path         string        `json:"path,omitempty"`
	Style        StyleView     `json:"style"`
	State        StateView     `json:"state"`
	ForThread    string        `json:"forThread,omitempty"`
	Detached     bool          `json:"detached,omitempty"`
	Rev          uint64        `json:"rev"`
	Enabled      bool          `json:"enabled"`
	WriteDeny    WriteDenyView `json:"writeDeny"`
}

func ViewOf(
	source folder.Folder,
	facts Facts,
) View {
	return View{
		ID:           source.ID,
		Space:        source.Space,
		Parent:       source.Parent,
		ParentThread: facts.ParentThread,
		Order:        source.Order,
		Owner:        source.Owner().String(),
		OwnerKey:     source.OwnerKey,
		Path:         source.Path,
		Style:        StyleViewOf(source.Style),
		State:        StateViewOf(source.State),
		ForThread:    source.ForThread().String(),
		Detached:     source.Detached,
		Rev:          source.Rev,
		Enabled:      source.Owner().IsUser() || facts.Enabled,
		WriteDeny:    facts.WriteDeny,
	}
}

func ViewsOf(
	sources []folder.Folder,
	facts map[string]Facts,
) (
	views []View,
) {
	views = make([]View, 0, len(sources))
	for _, source := range sources {
		views = append(views, ViewOf(source, facts[source.ID]))
	}
	slices.SortFunc(views, compareViews)
	return views
}

func compareViews(
	a View,
	b View,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.ID, b.ID))
}
