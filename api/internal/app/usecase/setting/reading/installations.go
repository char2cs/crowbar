package reading

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Installations interface {
	Installed() []extension.ID
}
