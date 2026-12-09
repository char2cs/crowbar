package forge

type repoReader interface {
	ProtectedBranches(cwd string) (branches []string, err error)
	OwnerAvatarURL(cwd string) (url string, err error)
}
