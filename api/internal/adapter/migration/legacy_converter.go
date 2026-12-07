package migration

import (
	"cmp"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type legacyConverter struct {
	pl    *legacyPlacer
	trees map[string]tree.Tree
	tally map[string]map[LegacyFate]int
}

func convertLegacy(
	pl *legacyPlacer,
	h LegacyHome,
) (
	trees []tree.Tree,
	tally map[string]map[LegacyFate]int,
) {
	c := &legacyConverter{pl: pl, trees: map[string]tree.Tree{}, tally: map[string]map[LegacyFate]int{}}
	c.nodes(h.Nodes)
	c.folders(h.Folders)
	c.chats(h.Chats)
	trees = slices.Collect(maps.Values(c.trees))
	slices.SortFunc(trees, byProject)
	return trees, c.tally
}

func (c *legacyConverter) into(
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

func (c *legacyConverter) count(
	project string,
	fate LegacyFate,
) {
	if c.tally[project] == nil {
		c.tally[project] = map[LegacyFate]int{}
	}
	c.tally[project][fate]++
}

func (c *legacyConverter) nodes(
	nodes []tree.Node,
) {
	for _, n := range nodes {
		t := c.into(n.ID)
		if !c.pl.alive(n) {
			c.count(t.ProjectID, FateDroppedOrphan)
			continue
		}
		if n.ParentID != "" && !c.pl.known[n.ParentID] {
			n.ParentID = ""
			c.count(t.ProjectID, FateRehungToRoot)
		}
		t.Nodes[n.ID] = n
	}
}

func (c *legacyConverter) folders(
	folders []tree.Folder,
) {
	for _, f := range folders {
		t := c.into(f.ID)
		kept, ok := c.pl.folders[f.ID]
		if !ok {
			c.count(t.ProjectID, FateDroppedOrphan)
			continue
		}
		t.Folders[f.ID] = kept
	}
}

func (c *legacyConverter) chats(
	chats []LegacyChat,
) {
	for _, chat := range chats {
		t := c.into(chat.ID)
		placement := chat.Placement
		if placement.ParentID != "" && !c.pl.known[placement.ParentID] {
			placement.ParentID = ""
			c.count(t.ProjectID, FateRehungToRoot)
		}
		t.Chats[chat.ID] = placement
	}
}

func byProject(
	a tree.Tree,
	b tree.Tree,
) (
	order int,
) {
	return cmp.Compare(a.ProjectID, b.ProjectID)
}
