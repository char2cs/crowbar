package ownership

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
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
	w legacy.Workspace,
) (
	key string,
) {
	if HasOwnPath(w) {
		return RepoOwnerKey(root) + pathKeyInfix + w.CheckoutPath
	}
	return RepoOwnerKey(root) + branchKeyInfix + w.RefName
}

func HasOwnPath(
	w legacy.Workspace,
) (
	has bool,
) {
	return w.Provisioning != legacy.Placeholder && w.CheckoutPath != ""
}
