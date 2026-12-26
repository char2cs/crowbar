package release

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Removal interface {
	Remove(id extension.ID) error
	Discard(id extension.ID, version string) error
	Recover() error
}
