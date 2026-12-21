package release

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Extraction interface {
	Extract(id extension.ID, version string, archive map[string][]byte) (created string, err error)
	VersionDir(id extension.ID, version string) string
}
