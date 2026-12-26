package input

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Retry struct {
	Thread   string
	Owner    extension.ID
	Declared []extension.ID
}
