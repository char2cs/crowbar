package source

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Installed interface {
	Installed() []extension.ID
}
