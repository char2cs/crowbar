package version

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Rotation interface {
	Activate(id domain.ExtensionID, version string) error
	Rollback(id domain.ExtensionID) error
	Settle(id domain.ExtensionID) error
}
