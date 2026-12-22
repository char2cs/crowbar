package version

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"

type Set struct {
	Catalog    release.Catalog
	Rotation   release.Rotation
	Removal    release.Removal
	Reader     release.Reader
	Extraction release.Extraction
}

func New(
	home string,
) Set {
	versions := &directory{home: home}
	return setOf(versions, versions)
}

func NewRebuildable(
	home string,
) Set {
	versions := &directory{home: home}
	return setOf(versions, rebuildable{directory: versions})
}

func setOf(
	versions *directory,
	extraction release.Extraction,
) Set {
	return Set{Catalog: versions, Rotation: versions, Removal: versions, Reader: versions, Extraction: extraction}
}
