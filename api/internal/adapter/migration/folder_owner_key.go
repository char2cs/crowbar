package migration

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
	w legacyWorkspace,
) (
	key string,
) {
	if hasOwnPath(w) {
		return repoOwnerKey(root) + pathKeyInfix + w.CheckoutPath
	}
	return repoOwnerKey(root) + branchKeyInfix + w.RefName
}

func hasOwnPath(
	w legacyWorkspace,
) (
	has bool,
) {
	return w.Provisioning != legacyPlaceholder && w.CheckoutPath != ""
}
