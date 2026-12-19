package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/port"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

type Deps struct {
	Exec    wiregit.Runner
	Clock   port.Clock
	Debug   port.Debugger
	Fetcher avatar.Fetcher
}
