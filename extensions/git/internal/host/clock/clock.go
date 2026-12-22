package clock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
)

func New(imports Imports) port.Clock {
	return wall{imports: imports}
}
