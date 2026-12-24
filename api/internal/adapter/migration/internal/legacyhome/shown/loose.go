package shown

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
)

func (s sidebar) homeFor(
	folder string,
) (
	home string,
) {
	if home = s.homeNear(folder, &[]string{}); home != "" {
		return home
	}
	return s.oldestHome()
}

func (s sidebar) homeNear(
	id string,
	seen *[]string,
) (
	home string,
) {
	*seen = append(*seen, id)
	for _, near := range append([]string{s.parentOf(id)}, s.childrenOf(id)...) {
		if home = s.homeOfRow(near, seen); home != "" {
			return home
		}
	}
	return ""
}

func (s sidebar) childrenOf(
	id string,
) (
	children []string,
) {
	for child, n := range s.nodes {
		if n.ParentID == id {
			children = append(children, child)
		}
	}
	for child, c := range s.chats {
		if c.Placement.ParentID == id {
			children = append(children, child)
		}
	}
	slices.Sort(children)
	return children
}

func (s sidebar) homeOfRow(
	id string,
	seen *[]string,
) (
	home string,
) {
	if slices.Contains(*seen, id) {
		return ""
	}
	if w := s.checkouts[id]; w.Kind == legacy.KindHome {
		return w.ID
	}
	if f, folder := s.folders[id]; folder && f.HomeID != "" {
		return f.HomeID
	}
	if _, folder := s.folders[id]; folder {
		return s.homeNear(id, seen)
	}
	return s.homes[s.repos[id].ProjectID]
}

func (s sidebar) oldestHome() (
	home string,
) {
	var oldest legacy.Workspace
	for _, w := range s.workspaces {
		first := oldest.ID == "" || older(w, oldest)
		if first && w.Kind == legacy.KindHome {
			oldest = w
		}
	}
	return oldest.ID
}

func older(
	candidate legacy.Workspace,
	current legacy.Workspace,
) bool {
	age := candidate.CreatedAt.Compare(current.CreatedAt)
	return cmp.Or(age, cmp.Compare(candidate.ProjectID, current.ProjectID)) < 0
}
