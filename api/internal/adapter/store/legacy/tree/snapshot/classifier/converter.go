package classifier

import (
	"cmp"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

type converter struct {
	pl    *placer
	trees map[string]tree.Tree
	tally map[string]map[snapshot.Fate]int
}

func convert(
	pl *placer,
	h snapshot.Home,
) (
	trees []tree.Tree,
	tally map[string]map[snapshot.Fate]int,
) {
	c := &converter{pl: pl, trees: map[string]tree.Tree{}, tally: map[string]map[snapshot.Fate]int{}}
	c.nodes(h.Nodes)
	c.folders(h.Folders)
	c.chats(h.Chats)
	trees = slices.Collect(maps.Values(c.trees))
	slices.SortFunc(trees, byProject)
	return trees, c.tally
}

func (c *converter) into(
	id string,
) (
	t tree.Tree,
) {
	project := cmp.Or(c.pl.projectFor(id), tree.Unplaced)
	if _, ok := c.trees[project]; !ok {
		c.trees[project] = tree.Empty(project)
	}
	return c.trees[project]
}

func (c *converter) count(
	project string,
	fate snapshot.Fate,
) {
	if c.tally[project] == nil {
		c.tally[project] = map[snapshot.Fate]int{}
	}
	c.tally[project][fate]++
}

func (c *converter) nodes(
	nodes []tree.Node,
) {
	for _, n := range nodes {
		t := c.into(n.ID)
		if !c.pl.alive(n) {
			c.count(t.ProjectID, snapshot.FateDroppedOrphan)
			continue
		}
		if n.ParentID != "" && !c.pl.known[n.ParentID] {
			n.ParentID = c.pl.repoOf(n.ID)
			c.count(t.ProjectID, snapshot.FateRehungToRoot)
		}
		t.Nodes[n.ID] = n
	}
}

func (c *converter) folders(
	folders []tree.Folder,
) {
	for _, f := range folders {
		t := c.into(f.ID)
		kept, ok := c.pl.folders[f.ID]
		if !ok {
			c.count(t.ProjectID, snapshot.FateDroppedOrphan)
			continue
		}
		t.Folders[f.ID] = kept
	}
}

func (c *converter) chats(
	chats []tree.Chat,
) {
	for _, chat := range chats {
		t := c.into(chat.ID)
		placement := chat.Placement
		if placement.ParentID != "" && !c.pl.known[placement.ParentID] {
			placement.ParentID = c.pl.groundOf(chat.Workspace)
			c.count(t.ProjectID, snapshot.FateRehungToRoot)
		}
		t.Chats[chat.ID] = placement
	}
}

func (pl *placer) repoOf(
	id string,
) (
	repo string,
) {
	return cmp.Or(pl.folders[id].RepositoryID, pl.wsRepo[id])
}

func (pl *placer) groundOf(
	workspace string,
) (
	ground string,
) {
	if pl.known[workspace] {
		return workspace
	}
	return ""
}

func byProject(
	a tree.Tree,
	b tree.Tree,
) (
	order int,
) {
	return cmp.Compare(a.ProjectID, b.ProjectID)
}
