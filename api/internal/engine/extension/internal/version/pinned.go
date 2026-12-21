package version

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
)

type Pinned struct {
	versions *directory
	version  string
}

func (p Pinned) Manifest(
	id extension.ID,
) (
	[]byte,
	error,
) {
	return p.File(id, layout.ManifestName)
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
