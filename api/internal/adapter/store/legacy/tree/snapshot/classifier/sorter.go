package classifier

import (
	"cmp"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

type sorter struct {
	pl       *placer
	nodes    map[string]tree.Node
	projects map[string]legacy.Project
	rows     []snapshot.Row
}

func (c *sorter) add(
	id string,
	class snapshot.Class,
	fate snapshot.Fate,
) {
	project := cmp.Or(c.pl.projectFor(id), tree.Unplaced)
	c.rows = append(c.rows, snapshot.Row{ID: id, Class: class, Fate: fate, ProjectID: project})
}

func (c *sorter) fate(
	id string,
	parent string,
) (
	fate snapshot.Fate,
) {
	switch {
	case c.pl.projectFor(id) == "":
		return snapshot.FateUnplaced
	case parent != "" && !c.pl.known[parent]:
		return snapshot.FateRehungToRoot
	default:
		return snapshot.FatePlaced
	}
}

func (c *sorter) keptFate(
	parent string,
) (
	fate snapshot.Fate,
) {
	if parent != "" && !c.pl.known[parent] {
		return snapshot.FateRehungToRoot
	}
	return snapshot.FatePlaced
}

func (c *sorter) projectRows(
	projects []legacy.Project,
) {
	for _, p := range projects {
		class := snapshot.ClassProject
		if p.Deleting {
			class = snapshot.ClassDeletingProject
		}
		c.rows = append(c.rows, snapshot.Row{ID: p.ID, Class: class, Fate: snapshot.FatePlaced, ProjectID: p.ID})
	}
}

func (c *sorter) repoRows(
	repos []legacy.Repository,
) {
	for _, r := range repos {
		parent := c.nodes[r.ID].ParentID
		c.add(r.ID, c.repoClass(r, parent), c.fate(r.ID, parent))
	}
}

func (c *sorter) repoClass(
	r legacy.Repository,
	parent string,
) (
	class snapshot.Class,
) {
	switch {
	case r.Deleting:
		return snapshot.ClassDeletingRepo
	case outsideProject(c.projects[r.ProjectID], r):
		return snapshot.ClassRepoOutsidePath
	case c.nodes[parent].Kind == tree.KindFolder:
		return snapshot.ClassRepoInUserFolder
	default:
		return snapshot.ClassRepo
	}
}

func outsideProject(
	p legacy.Project,
	r legacy.Repository,
) (
	outside bool,
) {
	if p.Path == "" || r.Path == "" {
		return false
	}
	rel, err := filepath.Rel(p.Path, r.Path)
	return err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (c *sorter) workspaceRows(
	workspaces []legacy.Workspace,
) {
	for _, w := range workspaces {
		parent := c.nodes[w.ID].ParentID
		c.add(w.ID, c.workspaceClass(w, parent), c.fate(w.ID, parent))
	}
}

func (c *sorter) workspaceClass(
	w legacy.Workspace,
	parent string,
) (
	class snapshot.Class,
) {
	_, underChat := c.pl.chatWS[parent]
	switch {
	case w.Status == legacy.StatusDeleted:
		return snapshot.ClassDeletedWorkspace
	case parent != "" && underChat:
		return snapshot.ClassWorkspaceUnderChat
	case w.Kind == legacy.KindHome:
		return snapshot.ClassHomeWorkspace
	case w.IsDefault && w.Provisioning == legacy.Shared:
		return snapshot.ClassDefaultCheckout
	case w.Provisioning == legacy.Placeholder && w.HeldByPath != "":
		return snapshot.ClassHeldPlaceholder
	case w.Provisioning == legacy.Placeholder:
		return snapshot.ClassUnheldPlaceholder
	default:
		return snapshot.ClassProvisioned
	}
}

func (c *sorter) folderRows(
	folders []tree.Folder,
) {
	for _, f := range folders {
		if _, live := c.pl.folders[f.ID]; !live {
			c.add(f.ID, snapshot.ClassUserFolder, snapshot.FateDroppedOrphan)
			continue
		}
		c.add(f.ID, snapshot.ClassUserFolder, c.fate(f.ID, c.nodes[f.ID].ParentID))
	}
}

func (c *sorter) chatRows(
	h snapshot.Home,
) {
	for _, chat := range h.Chats {
		c.add(chat.ID, snapshot.ClassChat, c.fate(chat.ID, chat.Placement.ParentID))
	}
	for _, id := range h.UnreadChats {
		c.add(id, snapshot.ClassUnknown, snapshot.FatePlaced)
	}
}

func (c *sorter) nodeRows(
	nodes []tree.Node,
) {
	for _, n := range nodes {
		switch {
		case !isKnownKind(n.Kind):
			c.add(n.ID, snapshot.ClassUnknown, c.keptFate(n.ParentID))
		case !c.pl.alive(n):
			c.add(n.ID, snapshot.ClassOrphan, snapshot.FateDroppedOrphan)
		}
	}
}

func isKnownKind(
	kind tree.Kind,
) (
	known bool,
) {
	_, err := tree.KindOf(string(kind))
	return err == nil
}
