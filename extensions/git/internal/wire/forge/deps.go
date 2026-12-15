package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

type Deps struct {
	Exec    wiregit.Runner
	Clock   forge.Clock
	Debug   forge.Debugger
	Fetcher forge.Fetcher
}
