package release

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Catalog interface {
	Current(id extension.ID) (string, error)
	Installed() (ids []extension.ID, err error)
	Pinned(version string) Reader
}
