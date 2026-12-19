package decorate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
)

type FullError struct {
	Target target.Target
}

func (e FullError) Error() string {
	return "decorate: decorations full for " + string(e.Target.Kind) + " " + e.Target.ID
}
