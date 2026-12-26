package process

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
)

func New(imports Imports) spawn.Process {
	return port{imports: imports}
}
