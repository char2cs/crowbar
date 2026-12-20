package version

import "github.com/char2cs/crowbar/api/internal/domain"

type Versions interface {
	Catalog
	Rotation
	Removal
	Reader
	Extract(id domain.ExtensionID, version string, archive map[string][]byte) (created string, err error)
	VersionDir(id domain.ExtensionID, version string) string
}

func New(
	home string,
) Versions {
	return &directory{home: home}
}
