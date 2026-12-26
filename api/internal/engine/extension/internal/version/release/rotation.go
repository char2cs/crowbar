package release

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Rotation interface {
	Activate(id extension.ID, version string) error
	Rollback(id extension.ID) error
	Settle(id extension.ID) error
}
