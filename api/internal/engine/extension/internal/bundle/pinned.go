package bundle

import "github.com/char2cs/crowbar/api/internal/domain"

type Pinned struct {
	versions *bundleVersions
	version  string
}

func (v *bundleVersions) Pinned(
	version string,
) Pinned {
	return Pinned{versions: v, version: version}
}

func (p Pinned) Manifest(
	id domain.ExtensionID,
) (
	[]byte,
	error,
) {
	return p.File(id, manifestName)
}

func (p Pinned) File(
	id domain.ExtensionID,
	name string,
) (
	[]byte,
	error,
) {
	return p.versions.fileAt(id, p.version, name)
}
