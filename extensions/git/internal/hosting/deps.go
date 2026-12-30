package hosting

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type Deps struct {
	Finder locate.Finder
	Exec   run.Exec
}
