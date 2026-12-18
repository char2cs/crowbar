package parent

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

type Space struct {
	nodes      map[string]node.Node
	workspaces map[string]workspace.Workspace
	repos      map[string]workspace.Repository
	outside    map[string]workspace.Repository
	owner      map[string]string
}

func NewSpace(
	home snapshot.Home,
	nodes map[string]node.Node,
	outside map[string]workspace.Repository,
	owner map[string]string,
) (
	parents Space,
) {
	parents = Space{
		nodes:      nodes,
		workspaces: map[string]workspace.Workspace{},
		repos:      map[string]workspace.Repository{},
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

func (p Space) Of(
	n node.Node,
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

func (p Space) ofWorkspace(
	w workspace.Workspace,
) (
	parent string,
) {
	hidden := w.Kind == workspace.KindHome || w.Status == workspace.StatusDeleted
	sharedCheckout := w.IsDefault && w.Provisioning == workspace.Shared
	switch {
	case hidden:
		return ""
	case sharedCheckout:
		return p.ofRepo(p.nodes[w.ID].ParentID)
	default:
		return w.ID
	}
}

func (p Space) ofRepo(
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
