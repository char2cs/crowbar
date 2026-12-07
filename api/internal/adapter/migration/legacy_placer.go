package migration

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type legacyPlacer struct {
	wsProject   map[string]string
	repoProject map[string]string
	chatWS      map[string]string
	homeOf      map[string]string
	parent      map[string]string
	children    map[string][]string
	folders     map[string]tree.Folder
	known       map[string]bool
}

func newLegacyPlacer(
	h LegacyHome,
) (
	pl *legacyPlacer,
) {
	pl = &legacyPlacer{
		wsProject:   map[string]string{},
		repoProject: map[string]string{},
		chatWS:      map[string]string{},
		homeOf:      map[string]string{},
		parent:      map[string]string{},
		children:    map[string][]string{},
		folders:     map[string]tree.Folder{},
		known:       map[string]bool{},
	}
	pl.indexRecords(h)
	pl.indexChats(h)
	pl.indexFolders(h)
	pl.indexNodes(h)
	pl.homeLooseFolders(oldestProject(h))
	return pl
}

func (pl *legacyPlacer) indexRecords(
	h LegacyHome,
) {
	for _, w := range h.Workspaces {
		pl.wsProject[w.ID] = w.ProjectID
		pl.known[w.ID] = true
		if w.Kind == domain.WorkspaceKindHome {
			pl.homeOf[w.ProjectID] = w.ID
		}
	}
	for _, r := range h.Repos {
		pl.repoProject[r.ID] = r.ProjectID
		pl.known[r.ID] = true
	}
}

func (pl *legacyPlacer) indexChats(
	h LegacyHome,
) {
	for _, c := range h.Chats {
		pl.chatWS[c.ID] = c.Workspace
		pl.known[c.ID] = true
		pl.hang(c.ID, c.Placement.ParentID)
	}
	for _, id := range h.UnreadChats {
		pl.chatWS[id] = ""
		pl.known[id] = true
	}
}

func (pl *legacyPlacer) indexFolders(
	h LegacyHome,
) {
	for _, f := range h.Folders {
		if pl.scopeLives(f) {
			pl.folders[f.ID] = f
			pl.known[f.ID] = true
		}
	}
}

func (pl *legacyPlacer) indexNodes(
	h LegacyHome,
) {
	for _, n := range h.Nodes {
		if pl.alive(n) {
			pl.known[n.ID] = true
		}
		pl.hang(n.ID, n.ParentID)
	}
}

func (pl *legacyPlacer) homeLooseFolders(
	oldest string,
) {
	fallback := pl.homeOf[oldest]
	for id, f := range pl.folders {
		if f.RepoID == "" && f.HomeID == "" {
			f.HomeID = cmp.Or(pl.homeNear(id, &[]string{}), fallback)
			pl.folders[id] = f
		}
	}
}

func (pl *legacyPlacer) alive(
	n tree.Node,
) (
	live bool,
) {
	switch n.Kind {
	case tree.KindChat:
		_, live = pl.chatWS[n.ID]
	case tree.KindWorkspace:
		_, live = pl.wsProject[n.ID]
	case tree.KindRepo:
		_, live = pl.repoProject[n.ID]
	case tree.KindFolder:
		_, live = pl.folders[n.ID]
	default:
		live = true
	}
	return live
}

func (pl *legacyPlacer) scopeLives(
	f tree.Folder,
) (
	live bool,
) {
	if f.RepoID != "" {
		_, live = pl.repoProject[f.RepoID]
		return live
	}
	if f.HomeID != "" {
		_, live = pl.wsProject[f.HomeID]
		return live
	}
	return true
}

func (pl *legacyPlacer) hang(
	id string,
	parent string,
) {
	if parent == "" {
		return
	}
	pl.parent[id] = parent
	pl.children[parent] = append(pl.children[parent], id)
}

func (pl *legacyPlacer) projectOf(
	id string,
	seen *[]string,
) (
	project string,
) {
	if slices.Contains(*seen, id) {
		return ""
	}
	*seen = append(*seen, id)
	if project = pl.ownProject(id); project != "" {
		return project
	}
	if parent := pl.parent[id]; parent != "" {
		return pl.projectOf(parent, seen)
	}
	return ""
}

func (pl *legacyPlacer) projectFor(
	id string,
) (
	project string,
) {
	return pl.projectOf(id, &[]string{})
}

func (pl *legacyPlacer) ownProject(
	id string,
) (
	project string,
) {
	if p, ok := pl.wsProject[id]; ok {
		return p
	}
	if p, ok := pl.repoProject[id]; ok {
		return p
	}
	if p := pl.wsProject[pl.chatWS[id]]; p != "" {
		return p
	}
	f, ok := pl.folders[id]
	if !ok {
		return ""
	}
	return cmp.Or(pl.repoProject[f.RepoID], pl.wsProject[f.HomeID])
}

func (pl *legacyPlacer) homeNear(
	id string,
	seen *[]string,
) (
	home string,
) {
	*seen = append(*seen, id)
	for _, n := range append([]string{pl.parent[id]}, pl.children[id]...) {
		if home = pl.homeOfRow(n, seen); home != "" {
			return home
		}
	}
	return ""
}

func (pl *legacyPlacer) homeOfRow(
	id string,
	seen *[]string,
) (
	home string,
) {
	if id == "" || slices.Contains(*seen, id) {
		return ""
	}
	if ws, ok := pl.chatWS[id]; ok {
		return ws
	}
	if f, ok := pl.folders[id]; ok {
		return cmp.Or(f.HomeID, pl.homeNear(id, seen))
	}
	if p, ok := pl.repoProject[id]; ok {
		return pl.homeOf[p]
	}
	return ""
}

func oldestProject(
	h LegacyHome,
) (
	project string,
) {
	var oldest *domain.Workspace
	for i := range h.Workspaces {
		w := &h.Workspaces[i]
		if w.Kind == domain.WorkspaceKindHome && olderHome(w, oldest) {
			oldest = w
		}
	}
	if oldest == nil {
		return ""
	}
	return oldest.ProjectID
}

func olderHome(
	candidate *domain.Workspace,
	current *domain.Workspace,
) (
	older bool,
) {
	if current == nil {
		return true
	}
	return cmp.Or(candidate.CreatedAt.Compare(current.CreatedAt), cmp.Compare(candidate.ProjectID, current.ProjectID)) < 0
}
