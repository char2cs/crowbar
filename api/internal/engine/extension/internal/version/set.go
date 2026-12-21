package version

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/role"

type Set struct {
	Catalog    role.Catalog
	Rotation   role.Rotation
	Removal    role.Removal
	Reader     role.Reader
	Extraction role.Extraction
}

func New(
	home string,
) Set {
	versions := &directory{home: home}
	return Set{Catalog: versions, Rotation: versions, Removal: versions, Reader: versions, Extraction: versions}
}
