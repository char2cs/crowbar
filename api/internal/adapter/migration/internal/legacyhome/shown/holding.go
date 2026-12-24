package shown

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
)

func (s sidebar) known(
	id string,
) bool {
	_, folder := s.folders[id]
	_, workspace := s.workspaces[id]
	_, repo := s.repos[id]
	_, chat := s.chats[id]
	return folder || workspace || repo || chat
}

func (s sidebar) indexCheckouts() {
	for id := range s.chats {
		s.checkouts[id] = s.checkoutOf(id)
	}
}

func (s sidebar) checkoutOf(
	id string,
) (
	checkout legacy.Workspace,
) {
	seen := []string{}
	repo := ""
	for id != "" && !slices.Contains(seen, id) {
		seen = append(seen, id)
		if c, chat := s.chats[id]; chat && c.Workspace != "" {
			return s.workspaces[c.Workspace]
		}
		if w, workspace := s.workspaces[id]; workspace {
			return w
		}
		repo = cmp.Or(s.folders[id].RepositoryID, repo)
		id = s.parentOf(id)
	}
	return legacy.Workspace{RepositoryID: repo}
}

func (s sidebar) parentOf(
	id string,
) (
	parent string,
) {
	if c, chat := s.chats[id]; chat {
		return c.Placement.ParentID
	}
	if n, placed := s.nodes[id]; placed {
		return n.ParentID
	}
	return ""
}

func (s sidebar) holds(
	repo string,
	id string,
) bool {
	if f, folder := s.folders[id]; folder {
		return f.RepositoryID == repo
	}
	if s.branch(id) {
		return s.workspaces[id].RepositoryID == repo
	}
	w, chat := s.checkouts[id]
	if !chat {
		return false
	}
	if s.ownsRow(id) && !s.branch(w.ID) {
		return false
	}
	if w.Kind == legacy.KindHome {
		return repo == ""
	}
	return w.RepositoryID == repo && w.Status != legacy.StatusDeleted
}

func (s sidebar) lost(
	repo string,
	parent string,
) bool {
	return parent != repo && s.known(parent) && !s.holds(repo, parent)
}

func (s sidebar) settle() {
	for id, n := range s.nodes {
		if f, folder := s.folders[id]; folder && s.lost(f.RepositoryID, n.ParentID) {
			n.ParentID = f.RepositoryID
		}
		if _, repo := s.repos[id]; repo && s.lost("", n.ParentID) {
			n.ParentID = ""
		}
	}
	for id, c := range s.chats {
		if !s.ownsRow(id) && s.lost(s.checkouts[id].RepositoryID, c.Placement.ParentID) {
			c.Placement.ParentID = ""
		}
	}
}
