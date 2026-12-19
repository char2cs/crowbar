package snapshot

import (
	"cmp"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

type legacyClassifier struct {
	pl       *legacyPlacer
	nodes    map[string]node.Node
	projects map[string]workspace.Project
	rows     []row.Row
}

func Classify(
	h Home,
) (
	snapshot Snapshot,
) {
	pl := newLegacyPlacer(h)
	trees, tally := convertLegacy(pl, h)
	c := &legacyClassifier{pl: pl, nodes: map[string]node.Node{}, projects: map[string]workspace.Project{}}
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
	return Snapshot{Home: h, Trees: trees, Rows: c.rows, Tally: tally}
}

func (c *legacyClassifier) add(
	id string,
	class row.Class,
	fate row.Fate,
) {
	project := cmp.Or(c.pl.projectFor(id), node.Unplaced)
	c.rows = append(c.rows, row.Row{ID: id, Class: class, Fate: fate, ProjectID: project})
}

func (c *legacyClassifier) fate(
	id string,
	parent string,
) (
	fate row.Fate,
) {
	switch {
	case c.pl.projectFor(id) == "":
		return row.FateUnplaced
	case parent != "" && !c.pl.known[parent]:
		return row.FateRehungToRoot
	default:
		return row.FatePlaced
	}
}

func (c *legacyClassifier) keptFate(
	parent string,
) (
	fate row.Fate,
) {
	if parent != "" && !c.pl.known[parent] {
		return row.FateRehungToRoot
	}
	return row.FatePlaced
}

func (c *legacyClassifier) projectRows(
	projects []workspace.Project,
) {
	for _, p := range projects {
		class := row.ClassProject
		if p.Deleting {
			class = row.ClassDeletingProject
		}
		c.rows = append(c.rows, row.Row{ID: p.ID, Class: class, Fate: row.FatePlaced, ProjectID: p.ID})
	}
}

func (c *legacyClassifier) repoRows(
	repos []workspace.Repository,
) {
	for _, r := range repos {
		parent := c.nodes[r.ID].ParentID
		c.add(r.ID, c.repoClass(r, parent), c.fate(r.ID, parent))
	}
}

func (c *legacyClassifier) repoClass(
	r workspace.Repository,
	parent string,
) (
	class row.Class,
) {
	switch {
	case r.Deleting:
		return row.ClassDeletingRepo
	case outsideProject(c.projects[r.ProjectID], r):
		return row.ClassRepoOutsidePath
	case c.nodes[parent].Kind == node.KindFolder:
		return row.ClassRepoInUserFolder
	default:
		return row.ClassRepo
	}
}

func outsideProject(
	p workspace.Project,
	r workspace.Repository,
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
	workspaces []workspace.Workspace,
) {
	for _, w := range workspaces {
		parent := c.nodes[w.ID].ParentID
		c.add(w.ID, c.workspaceClass(w, parent), c.fate(w.ID, parent))
	}
}

func (c *legacyClassifier) workspaceClass(
	w workspace.Workspace,
	parent string,
) (
	class row.Class,
) {
	_, underChat := c.pl.chatWS[parent]
	switch {
	case w.Status == workspace.StatusDeleted:
		return row.ClassDeletedWorkspace
	case parent != "" && underChat:
		return row.ClassWorkspaceUnderChat
	case w.Kind == workspace.KindHome:
		return row.ClassHomeWorkspace
	case w.IsDefault && w.Provisioning == workspace.Shared:
		return row.ClassDefaultCheckout
	case w.Provisioning == workspace.Placeholder && w.HeldByPath != "":
		return row.ClassHeldPlaceholder
	case w.Provisioning == workspace.Placeholder:
		return row.ClassUnheldPlaceholder
	default:
		return row.ClassProvisioned
	}
}

func (c *legacyClassifier) folderRows(
	folders []node.Folder,
) {
	for _, f := range folders {
		if _, live := c.pl.folders[f.ID]; !live {
			c.add(f.ID, row.ClassUserFolder, row.FateDroppedOrphan)
			continue
		}
		c.add(f.ID, row.ClassUserFolder, c.fate(f.ID, c.nodes[f.ID].ParentID))
	}
}

func (c *legacyClassifier) chatRows(
	h Home,
) {
	for _, chat := range h.Chats {
		c.add(chat.ID, row.ClassChat, c.fate(chat.ID, chat.Placement.ParentID))
	}
	for _, id := range h.UnreadChats {
		c.add(id, row.ClassUnknown, row.FatePlaced)
	}
}

func (c *legacyClassifier) nodeRows(
	nodes []node.Node,
) {
	for _, n := range nodes {
		switch {
		case !isKnownKind(n.Kind):
			c.add(n.ID, row.ClassUnknown, c.keptFate(n.ParentID))
		case !c.pl.alive(n):
			c.add(n.ID, row.ClassOrphan, row.FateDroppedOrphan)
		}
	}
}

func isKnownKind(
	kind node.Kind,
) (
	known bool,
) {
	_, err := node.KindOf(string(kind))
	return err == nil
}
