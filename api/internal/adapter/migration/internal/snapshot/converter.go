package snapshot

import (
	"cmp"
	"maps"
	"slices"

	chatpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
)

type legacyConverter struct {
	pl    *legacyPlacer
	trees map[string]node.Tree
	tally map[string]map[row.Fate]int
}

func convertLegacy(
	pl *legacyPlacer,
	h Home,
) (
	trees []node.Tree,
	tally map[string]map[row.Fate]int,
) {
	c := &legacyConverter{pl: pl, trees: map[string]node.Tree{}, tally: map[string]map[row.Fate]int{}}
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
	t node.Tree,
) {
	project := cmp.Or(c.pl.projectFor(id), node.Unplaced)
	if _, ok := c.trees[project]; !ok {
		c.trees[project] = node.Empty(project)
	}
	return c.trees[project]
}

func (c *legacyConverter) count(
	project string,
	fate row.Fate,
) {
	if c.tally[project] == nil {
		c.tally[project] = map[row.Fate]int{}
	}
	c.tally[project][fate]++
}

func (c *legacyConverter) nodes(
	nodes []node.Node,
) {
	for _, n := range nodes {
		t := c.into(n.ID)
		if !c.pl.alive(n) {
			c.count(t.ProjectID, row.FateDroppedOrphan)
			continue
		}
		if n.ParentID != "" && !c.pl.known[n.ParentID] {
			n.ParentID = ""
			c.count(t.ProjectID, row.FateRehungToRoot)
		}
		t.Nodes[n.ID] = n
	}
}

func (c *legacyConverter) folders(
	folders []node.Folder,
) {
	for _, f := range folders {
		t := c.into(f.ID)
		kept, ok := c.pl.folders[f.ID]
		if !ok {
			c.count(t.ProjectID, row.FateDroppedOrphan)
			continue
		}
		t.Folders[f.ID] = kept
	}
}

func (c *legacyConverter) chats(
	chats []chatpkg.Chat,
) {
	for _, chat := range chats {
		t := c.into(chat.ID)
		placement := chat.Placement
		if placement.ParentID != "" && !c.pl.known[placement.ParentID] {
			placement.ParentID = ""
			c.count(t.ProjectID, row.FateRehungToRoot)
		}
		t.Chats[chat.ID] = placement
	}
}

func byProject(
	a node.Tree,
	b node.Tree,
) (
	order int,
) {
	return cmp.Compare(a.ProjectID, b.ProjectID)
}
