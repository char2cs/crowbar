package version

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Removal interface {
	Remove(id domain.ExtensionID) error
	Discard(id domain.ExtensionID, version string) error
	Recover() error
}
