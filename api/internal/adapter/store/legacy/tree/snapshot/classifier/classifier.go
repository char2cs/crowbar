package classifier

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

func Classify(
	h snapshot.Home,
) (
	snap snapshot.Snapshot,
) {
	pl := newPlacer(h)
	trees, tally := convert(pl, h)
	c := &sorter{pl: pl, nodes: map[string]tree.Node{}, projects: map[string]legacy.Project{}}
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
	return snapshot.Snapshot{Home: h, Trees: trees, Rows: c.rows, Tally: tally}
}
