package version

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/store"

type Set struct {
	Catalog    store.Catalog
	Rotation   store.Rotation
	Removal    store.Removal
	Reader     store.Reader
	Extraction store.Extraction
}

func New(
	home string,
) Set {
	versions := &directory{home: home}
	return Set{Catalog: versions, Rotation: versions, Removal: versions, Reader: versions, Extraction: versions}
}
