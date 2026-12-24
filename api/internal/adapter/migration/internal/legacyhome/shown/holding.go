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
	repo, home := "", ""
	for id != "" && !slices.Contains(seen, id) {
		seen = append(seen, id)
		if c, chat := s.chats[id]; chat && c.Workspace != "" {
			return s.workspaces[c.Workspace]
		}
		if w, workspace := s.workspaces[id]; workspace {
			return w
		}
		if _, row := s.repos[id]; row {
			return legacy.Workspace{RepositoryID: id}
		}
		repo = cmp.Or(s.folders[id].RepositoryID, repo)
		home = cmp.Or(s.folders[id].HomeID, home)
		id = s.parentOf(id)
	}
	return legacy.Workspace{RepositoryID: repo, ProjectID: s.workspaces[home].ProjectID}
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
	if s.worktree(id) {
		return s.workspaces[id].RepositoryID == repo
	}
	w, chat := s.checkouts[id]
	if !chat {
		return false
	}
	if s.ownsRow(id) && !s.worktree(w.ID) {
		return false
	}
	if w.Kind == legacy.KindHome {
		return repo == ""
	}
	return w.RepositoryID == repo && w.Status != legacy.StatusDeleted
}

func (s sidebar) lost(
	child string,
	repo string,
	parent string,
) bool {
	if parent == repo || !s.known(parent) {
		return false
	}
	return !s.holds(repo, parent) || s.apart(child, parent)
}

func (s sidebar) apart(
	child string,
	parent string,
) bool {
	one, other := s.projectOf(child), s.projectOf(parent)
	return one != "" && other != "" && one != other
}

func (s sidebar) projectOf(
	id string,
) (
	project string,
) {
	if w, chat := s.checkouts[id]; chat {
		return w.ProjectID
	}
	if r, repo := s.repos[id]; repo {
		return r.ProjectID
	}
	if f, folder := s.folders[id]; folder && f.RepositoryID != "" {
		return s.repos[f.RepositoryID].ProjectID
	}
	if f, folder := s.folders[id]; folder {
		return s.workspaces[cmp.Or(f.HomeID, s.homeFor(id))].ProjectID
	}
	return s.workspaces[id].ProjectID
}

func (s sidebar) cutLoops() {
	looped := []string{}
	for id := range s.chats {
		if s.loops(id) {
			looped = append(looped, id)
		}
	}
	for id := range s.folders {
		if s.loops(id) {
			looped = append(looped, id)
		}
	}
	for _, id := range looped {
		s.cut(id)
	}
}

func (s sidebar) loops(
	id string,
) bool {
	seen := []string{}
	for at := s.parentOf(id); at != "" && !s.worktree(at); at = s.parentOf(at) {
		if slices.Contains(seen, at) {
			break
		}
		if at == id {
			return true
		}
		seen = append(seen, at)
	}
	return false
}

func (s sidebar) cut(
	id string,
) {
	if c, chat := s.chats[id]; chat {
		c.Placement.ParentID = ""
		if c.Workspace == "" {
			c.Workspace = s.fallbackCheckout(id)
			s.checkouts[id] = s.workspaces[c.Workspace]
		}
		return
	}
	if n, placed := s.nodes[id]; placed {
		n.ParentID = s.folders[id].RepositoryID
	}
}

func (s sidebar) settle() {
	for id, n := range s.nodes {
		if f, folder := s.folders[id]; folder && s.lost(id, f.RepositoryID, n.ParentID) {
			n.ParentID = f.RepositoryID
		}
		if _, repo := s.repos[id]; repo && s.lost(id, "", n.ParentID) {
			n.ParentID = ""
		}
	}
	for id := range s.chats {
		if !s.ownsRow(id) {
			s.settleChat(id)
		}
	}
}

func (s sidebar) settleChat(
	id string,
) {
	c, repo := s.chats[id], s.checkouts[id].RepositoryID
	_, onRepository := s.repos[c.Placement.ParentID]
	homeless := c.Workspace == "" && !s.known(c.Placement.ParentID)
	stays := !onRepository && !homeless
	if stays && !s.lost(id, repo, c.Placement.ParentID) {
		return
	}
	c.Placement.ParentID = ""
	if c.Workspace == "" {
		c.Workspace = s.fallbackCheckout(id)
	}
}

func (s sidebar) fallbackCheckout(
	id string,
) (
	workspace string,
) {
	checkout := s.checkouts[id]
	if checkout.ID != "" {
		return checkout.ID
	}
	if checkout.RepositoryID != "" {
		return s.defaultCheckout(checkout.RepositoryID)
	}
	return s.oldestHome()
}

func (s sidebar) defaultCheckout(
	repo string,
) (
	id string,
) {
	for _, w := range s.workspaces {
		live := w.IsDefault && w.Status != legacy.StatusDeleted
		if live && w.RepositoryID == repo {
			return w.ID
		}
	}
	return ""
}
