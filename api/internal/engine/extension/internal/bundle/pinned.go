package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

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
	id extension.ID,
) (
	[]byte,
	error,
) {
	return p.File(id, manifestName)
}

func (p Pinned) File(
	id extension.ID,
	name string,
) (
	[]byte,
	error,
) {
	return p.versions.fileAt(id, p.version, name)
}
