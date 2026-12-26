package classifier

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

type placer struct {
	wsProject   map[string]string
	wsRepo      map[string]string
	repoProject map[string]string
	chatWS      map[string]string
	parent      map[string]string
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
		parent:      map[string]string{},
		folders:     map[string]tree.Folder{},
		known:       map[string]bool{},
	}
	pl.indexRecords(h)
	pl.indexChats(h)
	pl.indexFolders(h)
	pl.indexNodes(h)
	return pl
}

func (pl *placer) indexRecords(
	h snapshot.Home,
) {
	for _, w := range h.Workspaces {
		pl.wsProject[w.ID] = w.ProjectID
		pl.wsRepo[w.ID] = w.RepositoryID
		pl.known[w.ID] = true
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
