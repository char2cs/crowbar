package version

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
)

type Pinned struct {
	versions *directory
	version  string
}

func (p Pinned) Manifest(
	id domain.ExtensionID,
) (
	[]byte,
	error,
) {
	return p.File(id, layout.ManifestName)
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
