package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type spaceParents struct {
	nodes      map[string]tree.Node
	workspaces map[string]domain.Workspace
	repos      map[string]domain.Repository
	outside    map[string]domain.Repository
	owner      map[string]string
}

func newSpaceParents(
	home LegacyHome,
	nodes map[string]tree.Node,
	outside map[string]domain.Repository,
	owner map[string]string,
) (
	parents spaceParents,
) {
	parents = spaceParents{
		nodes:      nodes,
		workspaces: map[string]domain.Workspace{},
		repos:      map[string]domain.Repository{},
		outside:    outside,
		owner:      owner,
	}
	for _, w := range home.Workspaces {
		parents.workspaces[w.ID] = w
	}
	for _, r := range home.Repos {
		parents.repos[r.ID] = r
	}
	return parents
}

func (p spaceParents) of(
	n tree.Node,
	space string,
) (
	parent string,
) {
	id := n.ParentID
	if p.owner[id] == space {
		return id
	}
	if w, ok := p.workspaces[id]; ok {
		return p.ofWorkspace(w)
	}
	return p.ofRepo(id)
}

func (p spaceParents) ofWorkspace(
	w domain.Workspace,
) (
	parent string,
) {
	hidden := w.Kind == domain.WorkspaceKindHome || w.Status == domain.WorkspaceStatusDeleted
	sharedCheckout := w.IsDefault && w.Provisioning == domain.WorkspaceShared
	switch {
	case hidden:
		return ""
	case sharedCheckout:
		return p.ofRepo(p.nodes[w.ID].ParentID)
	default:
		return w.ID
	}
}

func (p spaceParents) ofRepo(
	id string,
) (
	parent string,
) {
	_, isRepo := p.repos[id]
	_, outside := p.outside[id]
	if !isRepo || outside {
		return ""
	}
	return id
}
