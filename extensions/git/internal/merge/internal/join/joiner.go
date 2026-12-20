package join

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/settle"
)

type joiner struct {
	session Session
	leaver  settle.Leaver
	logger  dep.Logger
}
