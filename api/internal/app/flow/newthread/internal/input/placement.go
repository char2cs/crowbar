package input

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Placement struct {
	Space    string
	Thread   string
	Owner    extension.ID
	Returned string
}
