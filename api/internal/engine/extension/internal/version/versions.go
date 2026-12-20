package version

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Versions interface {
	Catalog
	Rotation
	Removal
	Reader
	Extract(id extension.ID, version string, archive map[string][]byte) (created string, err error)
	VersionDir(id extension.ID, version string) string
}

func New(
	home string,
) Versions {
	return &directory{home: home}
}
