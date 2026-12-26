package shown

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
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
		if c, chat := s.chats[id]; chat && s.runsIn(c.Workspace, repo) {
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

func (s sidebar) runsIn(
	workspace string,
	repo string,
) bool {
	adopted := repo != "" && s.workspaces[workspace].Kind == legacy.KindHome
	return workspace != "" && !adopted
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

func (s sidebar) mustDetach(
	child string,
	repo string,
	parent string,
) bool {
	if parent == repo || !s.known(parent) {
		return false
	}
	return !s.holds(repo, parent) || s.inDifferentProjects(child, parent)
}

func (s sidebar) inDifferentProjects(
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
	if f, folder := s.folders[id]; folder {
		return cmp.Or(s.repos[f.RepositoryID].ProjectID, s.workspaces[f.HomeID].ProjectID)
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
	for below, at := id, s.parentOf(id); at != ""; below, at = at, s.parentOf(at) {
		if _, workspace := s.workspaces[at]; workspace {
			break
		}
		if s.roots(at, below) {
			break
		}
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

func (s sidebar) roots(
	id string,
	row string,
) bool {
	_, repo := s.repos[id]
	return repo && id == cmp.Or(s.folders[row].RepositoryID, s.checkouts[row].RepositoryID)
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

func (s sidebar) adoptCheckouts() {
	for id, c := range s.chats {
		checkout := s.checkouts[id]
		reached := checkout.ID != "" || checkout.RepositoryID != ""
		kept := s.runsIn(c.Workspace, checkout.RepositoryID) || s.ownsRow(id)
		if kept || !reached {
			continue
		}
		s.adopt(id, c)
	}
}

func (s sidebar) adopt(
	id string,
	c *tree.Chat,
) {
	if c.Workspace = s.fallbackCheckout(id); c.Workspace != "" {
		s.checkouts[id] = s.workspaces[c.Workspace]
	}
}

func (s sidebar) settle() {
	for id, n := range s.nodes {
		if f, folder := s.folders[id]; folder && s.mustDetach(id, f.RepositoryID, n.ParentID) {
			n.ParentID = f.RepositoryID
		}
		if _, repo := s.repos[id]; repo && s.mustDetach(id, "", n.ParentID) {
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
	if stays && !s.mustDetach(id, repo, c.Placement.ParentID) {
		return
	}
	if c.Workspace == "" {
		c.Workspace = s.fallbackCheckout(id)
	}
	if c.Workspace != "" {
		c.Placement.ParentID = ""
	}
}

func (s sidebar) fallbackCheckout(
	id string,
) (
	workspace string,
) {
	checkout := s.checkouts[id]
	if checkout.ID != "" && checkout.Status != legacy.StatusDeleted {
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
	var best legacy.Workspace
	for _, w := range s.workspaces {
		live := w.IsDefault && w.Status != legacy.StatusDeleted
		first := best.ID == "" || older(w, best)
		own := live && w.RepositoryID == repo
		if own && first {
			best = w
		}
	}
	return best.ID
}
