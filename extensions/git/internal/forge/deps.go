package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge/port"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type Deps struct {
	Exec  run.Exec
	Clock port.Clock
	Debug port.Debugger
}
