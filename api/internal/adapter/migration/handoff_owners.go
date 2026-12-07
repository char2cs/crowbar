package migration

import "github.com/char2cs/crowbar/api/internal/domain"

type handoffOwners struct {
	keys map[string]string
}

func newHandoffOwners(
	repos []domain.Repository,
	workspaces []domain.Workspace,
) (
	owners handoffOwners,
) {
	owners = handoffOwners{keys: map[string]string{}}
	roots := map[string]string{}
	for _, repo := range repos {
		roots[repo.ID] = repo.Path
	}
	for _, ws := range workspaces {
		root, known := roots[ws.RepoID]
		if !known || handoffWithoutFolder(ws) {
			continue
		}
		owners.keys[ws.ID] = handoffOwnerKey(root, ws)
	}
	return owners
}

func (o handoffOwners) key(
	workspaceID string,
) (
	key string,
	ok bool,
) {
	key, ok = o.keys[workspaceID]
	return key, ok
}

func handoffWithoutFolder(
	ws domain.Workspace,
) (
	without bool,
) {
	isHome := ws.Kind == domain.WorkspaceKindHome
	isDeleted := ws.Status == domain.WorkspaceStatusDeleted
	return isHome || isDeleted
}

func handoffOwnerKey(
	root string,
	ws domain.Workspace,
) (
	key string,
) {
	repo := "repo:" + root
	hasPath := ws.WorktreePath != "" && ws.Provisioning != domain.WorkspacePlaceholder
	switch {
	case !hasPath:
		return repo + "/branch:" + ws.Branch
	case ws.WorktreePath == root:
		return repo
	default:
		return repo + "/wt:" + ws.WorktreePath
	}
}
