package parent

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

type Space struct {
	nodes      map[string]tree.Node
	workspaces map[string]legacy.Workspace
	repos      map[string]legacy.Repository
	outside    map[string]legacy.Repository
	owner      map[string]string
}

func NewSpace(
	home snapshot.Home,
	nodes map[string]tree.Node,
	outside map[string]legacy.Repository,
	owner map[string]string,
) (
	parents Space,
) {
	parents = Space{
		nodes:      nodes,
		workspaces: map[string]legacy.Workspace{},
		repos:      map[string]legacy.Repository{},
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

func (p Space) ofWorkspace(
	w legacy.Workspace,
) (
	parent string,
) {
	hidden := w.Kind == legacy.KindHome || w.Status == legacy.StatusDeleted
	sharedCheckout := w.IsDefault && w.Provisioning == legacy.Shared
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
