package shown

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

func (s sidebar) adoptLoose(
	folders []tree.Folder,
) {
	for i, f := range folders {
		if f.RepositoryID != "" || f.HomeID != "" {
			continue
		}
		folders[i].HomeID = cmp.Or(s.homeNear(f.ID, map[string]struct{}{}), s.oldestHome())
		s.folders[f.ID] = folders[i]
	}
}

func (s sidebar) indexChildren() {
	for id, n := range s.nodes {
		s.children[n.ParentID] = append(s.children[n.ParentID], id)
	}
	for id, c := range s.chats {
		s.children[c.Placement.ParentID] = append(s.children[c.Placement.ParentID], id)
	}
	for _, under := range s.children {
		slices.Sort(under)
	}
}

func (s sidebar) homeNear(
	id string,
	seen map[string]struct{},
) (
	home string,
) {
	seen[id] = struct{}{}
	for _, near := range append([]string{s.parentOf(id)}, s.children[id]...) {
		if home = s.homeOfRow(near, seen); home != "" {
			return home
		}
	}
	return ""
}

func (s sidebar) homeOfRow(
	id string,
	seen map[string]struct{},
) (
	home string,
) {
	if _, visited := seen[id]; visited {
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
	project := cmp.Compare(candidate.ProjectID, current.ProjectID)
	return cmp.Or(age, project, cmp.Compare(candidate.ID, current.ID)) < 0
}
