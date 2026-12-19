package handoffrecord

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

type Owners struct {
	keys map[string]string
}

func NewHandoffOwners(
	repos []workspace.Repository,
	workspaces []workspace.Workspace,
) (
	owners Owners,
) {
	owners = Owners{keys: map[string]string{}}
	roots := map[string]string{}
	for _, repo := range repos {
		roots[repo.ID] = repo.Path
	}
	for _, ws := range workspaces {
		root, known := roots[ws.RepositoryID]
		if !known || handoffWithoutFolder(ws) {
			continue
		}
		owners.keys[ws.ID] = handoffOwnerKey(root, ws)
	}
	return owners
}

func (o Owners) Key(
	workspaceID string,
) (
	key string,
	ok bool,
) {
	key, ok = o.keys[workspaceID]
	return key, ok
}

func handoffWithoutFolder(
	ws workspace.Workspace,
) (
	without bool,
) {
	isHome := ws.Kind == workspace.KindHome
	isDeleted := ws.Status == workspace.StatusDeleted
	return isHome || isDeleted
}

func handoffOwnerKey(
	root string,
	ws workspace.Workspace,
) (
	key string,
) {
	repo := "repo:" + root
	hasPath := ws.CheckoutPath != "" && ws.Provisioning != workspace.Placeholder
	switch {
	case !hasPath:
		return repo + "/branch:" + ws.RefName
	case ws.CheckoutPath == root:
		return repo
	default:
		return repo + "/wt:" + ws.CheckoutPath
	}
}
