package version

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
)

type pinned struct {
	versions *directory
	version  string
}

func (p pinned) Manifest(
	id extension.ID,
) (
	[]byte,
	error,
) {
	return p.File(id, layout.ManifestName)
}

func (p pinned) File(
	id extension.ID,
	name string,
) (
	[]byte,
	error,
) {
	return p.versions.fileAt(id, p.version, name)
}
