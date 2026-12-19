package ownership

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

const (
	repoKeyPrefix  = "repo:"
	pathKeyInfix   = "/wt:"
	branchKeyInfix = "/branch:"
)

func RepoOwnerKey(
	root string,
) (
	key string,
) {
	return repoKeyPrefix + root
}

func WorkspaceOwnerKey(
	root string,
	w workspace.Workspace,
) (
	key string,
) {
	if HasOwnPath(w) {
		return RepoOwnerKey(root) + pathKeyInfix + w.CheckoutPath
	}
	return RepoOwnerKey(root) + branchKeyInfix + w.RefName
}

func HasOwnPath(
	w workspace.Workspace,
) (
	has bool,
) {
	return w.Provisioning != workspace.Placeholder && w.CheckoutPath != ""
}
