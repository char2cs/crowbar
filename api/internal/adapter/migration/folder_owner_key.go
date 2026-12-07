package migration

import "github.com/char2cs/crowbar/api/internal/domain"

const (
	repoKeyPrefix  = "repo:"
	pathKeyInfix   = "/wt:"
	branchKeyInfix = "/branch:"
)

func repoOwnerKey(
	root string,
) (
	key string,
) {
	return repoKeyPrefix + root
}

func workspaceOwnerKey(
	root string,
	w domain.Workspace,
) (
	key string,
) {
	if hasOwnPath(w) {
		return repoOwnerKey(root) + pathKeyInfix + w.WorktreePath
	}
	return repoOwnerKey(root) + branchKeyInfix + w.Branch
}

func hasOwnPath(
	w domain.Workspace,
) (
	has bool,
) {
	return w.Provisioning != domain.WorkspacePlaceholder && w.WorktreePath != ""
}
