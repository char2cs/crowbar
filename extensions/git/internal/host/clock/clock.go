package clock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/clock"
)

func New(imports Imports) clock.Clock {
	return wall{imports: imports}
}
