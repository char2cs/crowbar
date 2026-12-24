package classifier

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

type placer struct {
	wsProject   map[string]string
	wsRepo      map[string]string
	repoProject map[string]string
	chatWS      map[string]string
	homeOf      map[string]string
	parent      map[string]string
	children    map[string][]string
	folders     map[string]tree.Folder
	known       map[string]bool
}

func newPlacer(
	h snapshot.Home,
) (
	pl *placer,
) {
	pl = &placer{
		wsProject:   map[string]string{},
		wsRepo:      map[string]string{},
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

func (pl *placer) indexRecords(
	h snapshot.Home,
) {
	for _, w := range h.Workspaces {
		pl.wsProject[w.ID] = w.ProjectID
		pl.wsRepo[w.ID] = w.RepositoryID
		pl.known[w.ID] = true
		if w.Kind == legacy.KindHome {
			pl.homeOf[w.ProjectID] = w.ID
		}
	}
	for _, r := range h.Repos {
		pl.repoProject[r.ID] = r.ProjectID
		pl.known[r.ID] = true
	}
}

func (pl *placer) indexChats(
	h snapshot.Home,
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

func (pl *placer) indexFolders(
	h snapshot.Home,
) {
	for _, f := range h.Folders {
		if pl.scopeLives(f) {
			pl.folders[f.ID] = f
			pl.known[f.ID] = true
		}
	}
}

func (pl *placer) indexNodes(
	h snapshot.Home,
) {
	for _, n := range h.Nodes {
		if pl.alive(n) {
			pl.known[n.ID] = true
		}
		pl.hang(n.ID, n.ParentID)
	}
}

func (pl *placer) homeLooseFolders(
	oldest string,
) {
	fallback := pl.homeOf[oldest]
	for id, f := range pl.folders {
		if f.RepositoryID == "" && f.HomeID == "" {
			f.HomeID = cmp.Or(pl.homeNear(id, &[]string{}), fallback)
			pl.folders[id] = f
		}
	}
}

func (pl *placer) alive(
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

func (pl *placer) scopeLives(
	f tree.Folder,
) (
	live bool,
) {
	if f.RepositoryID != "" {
		_, live = pl.repoProject[f.RepositoryID]
		return live
	}
	if f.HomeID != "" {
		_, live = pl.wsProject[f.HomeID]
		return live
	}
	return true
}

func (pl *placer) hang(
	id string,
	parent string,
) {
	if parent == "" {
		return
	}
	pl.parent[id] = parent
	pl.children[parent] = append(pl.children[parent], id)
}

func (pl *placer) projectOf(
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

func (pl *placer) projectFor(
	id string,
) (
	project string,
) {
	return pl.projectOf(id, &[]string{})
}

func (pl *placer) ownProject(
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
	return cmp.Or(pl.repoProject[f.RepositoryID], pl.wsProject[f.HomeID])
}

func (pl *placer) homeNear(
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

func (pl *placer) homeOfRow(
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
	h snapshot.Home,
) (
	project string,
) {
	var oldest *legacy.Workspace
	for i := range h.Workspaces {
		w := &h.Workspaces[i]
		if w.Kind == legacy.KindHome && olderHome(w, oldest) {
			oldest = w
		}
	}
	if oldest == nil {
		return ""
	}
	return oldest.ProjectID
}

func olderHome(
	candidate *legacy.Workspace,
	current *legacy.Workspace,
) (
	older bool,
) {
	if current == nil {
		return true
	}
	return cmp.Or(candidate.CreatedAt.Compare(current.CreatedAt), cmp.Compare(candidate.ProjectID, current.ProjectID)) < 0
}
