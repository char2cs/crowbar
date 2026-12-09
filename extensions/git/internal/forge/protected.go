package forge

import "slices"

func defaultProtected() []string {
	return []string{"main", "develop", "master"}
}

func (f *Forge) protectedOf(
	found detection,
	reader repoReader,
	cwd string,
) (
	branches []string,
	err error,
) {
	if cached, hit := f.protected.get(found.Remote); hit {
		return cached, nil
	}
	branches, err = reader.ProtectedBranches(cwd)
	if err != nil {
		return nil, err
	}
	f.protected.put(found.Remote, branches, protectedTTL)
	return branches, nil
}

func (f *Forge) isProtected(
	found detection,
	reader repoReader,
	cwd string,
	branch string,
) (
	protected bool,
	err error,
) {
	branches, err := f.protectedOf(found, reader, cwd)
	if err != nil {
		return false, err
	}
	return slices.Contains(branches, branch), nil
}
