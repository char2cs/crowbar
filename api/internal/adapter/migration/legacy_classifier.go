package migration

import (
	"cmp"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type legacyClassifier struct {
	pl       *legacyPlacer
	nodes    map[string]tree.Node
	projects map[string]domain.Project
	rows     []LegacyRow
}

func Classify(
	h LegacyHome,
) (
	snapshot LegacySnapshot,
) {
	pl := newLegacyPlacer(h)
	trees, tally := convertLegacy(pl, h)
	c := &legacyClassifier{pl: pl, nodes: map[string]tree.Node{}, projects: map[string]domain.Project{}}
	for _, n := range h.Nodes {
		c.nodes[n.ID] = n
	}
	for _, p := range h.Projects {
		c.projects[p.ID] = p
	}
	c.projectRows(h.Projects)
	c.repoRows(h.Repos)
	c.workspaceRows(h.Workspaces)
	c.folderRows(h.Folders)
	c.chatRows(h)
	c.nodeRows(h.Nodes)
	return LegacySnapshot{Home: h, Trees: trees, Rows: c.rows, Tally: tally}
}

func (c *legacyClassifier) add(
	id string,
	class LegacyClass,
	fate LegacyFate,
) {
	project := cmp.Or(c.pl.projectFor(id), tree.Unplaced)
	c.rows = append(c.rows, LegacyRow{ID: id, Class: class, Fate: fate, ProjectID: project})
}

func (c *legacyClassifier) fate(
	id string,
	parent string,
) (
	fate LegacyFate,
) {
	switch {
	case c.pl.projectFor(id) == "":
		return FateUnplaced
	case parent != "" && !c.pl.known[parent]:
		return FateRehungToRoot
	default:
		return FatePlaced
	}
}

func (c *legacyClassifier) keptFate(
	parent string,
) (
	fate LegacyFate,
) {
	if parent != "" && !c.pl.known[parent] {
		return FateRehungToRoot
	}
	return FatePlaced
}

func (c *legacyClassifier) projectRows(
	projects []domain.Project,
) {
	for _, p := range projects {
		class := ClassProject
		if p.Deleting {
			class = ClassDeletingProject
		}
		c.rows = append(c.rows, LegacyRow{ID: p.ID, Class: class, Fate: FatePlaced, ProjectID: p.ID})
	}
}

func (c *legacyClassifier) repoRows(
	repos []domain.Repository,
) {
	for _, r := range repos {
		parent := c.nodes[r.ID].ParentID
		c.add(r.ID, c.repoClass(r, parent), c.fate(r.ID, parent))
	}
}

func (c *legacyClassifier) repoClass(
	r domain.Repository,
	parent string,
) (
	class LegacyClass,
) {
	switch {
	case r.Deleting:
		return ClassDeletingRepo
	case outsideProject(c.projects[r.ProjectID], r):
		return ClassRepoOutsidePath
	case c.nodes[parent].Kind == tree.KindFolder:
		return ClassRepoInUserFolder
	default:
		return ClassRepo
	}
}

func outsideProject(
	p domain.Project,
	r domain.Repository,
) (
	outside bool,
) {
	if p.Path == "" || r.Path == "" {
		return false
	}
	rel, err := filepath.Rel(p.Path, r.Path)
	return err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (c *legacyClassifier) workspaceRows(
	workspaces []domain.Workspace,
) {
	for _, w := range workspaces {
		parent := c.nodes[w.ID].ParentID
		c.add(w.ID, c.workspaceClass(w, parent), c.fate(w.ID, parent))
	}
}

func (c *legacyClassifier) workspaceClass(
	w domain.Workspace,
	parent string,
) (
	class LegacyClass,
) {
	_, underChat := c.pl.chatWS[parent]
	switch {
	case w.Status == domain.WorkspaceStatusDeleted:
		return ClassDeletedWorkspace
	case parent != "" && underChat:
		return ClassWorkspaceUnderChat
	case w.Kind == domain.WorkspaceKindHome:
		return ClassHomeWorkspace
	case w.IsDefault && w.Provisioning == domain.WorkspaceShared:
		return ClassDefaultCheckout
	case w.Provisioning == domain.WorkspacePlaceholder && w.HeldByPath != "":
		return ClassHeldPlaceholder
	case w.Provisioning == domain.WorkspacePlaceholder:
		return ClassUnheldPlaceholder
	default:
		return ClassProvisioned
	}
}

func (c *legacyClassifier) folderRows(
	folders []tree.Folder,
) {
	for _, f := range folders {
		if _, live := c.pl.folders[f.ID]; !live {
			c.add(f.ID, ClassUserFolder, FateDroppedOrphan)
			continue
		}
		c.add(f.ID, ClassUserFolder, c.fate(f.ID, c.nodes[f.ID].ParentID))
	}
}

func (c *legacyClassifier) chatRows(
	h LegacyHome,
) {
	for _, chat := range h.Chats {
		c.add(chat.ID, ClassChat, c.fate(chat.ID, chat.Placement.ParentID))
	}
	for _, id := range h.UnreadChats {
		c.add(id, ClassUnknown, FatePlaced)
	}
}

func (c *legacyClassifier) nodeRows(
	nodes []tree.Node,
) {
	for _, n := range nodes {
		switch {
		case !isKnownKind(n.Kind):
			c.add(n.ID, ClassUnknown, c.keptFate(n.ParentID))
		case !c.pl.alive(n):
			c.add(n.ID, ClassOrphan, FateDroppedOrphan)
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
