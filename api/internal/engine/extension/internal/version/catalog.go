package version

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Catalog interface {
	Current(id domain.ExtensionID) (string, error)
	Installed() (ids []domain.ExtensionID, err error)
	Pinned(version string) Pinned
}
