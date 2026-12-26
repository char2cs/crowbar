package move

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
)

type mover struct {
	leaver  settle.Leaver
	aborter Aborter
}
