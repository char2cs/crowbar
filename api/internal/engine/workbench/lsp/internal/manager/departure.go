package manager

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
)

type departure[S launch.Server] struct {
	srv     S
	vacated bool
	notify  func(cwd string)
}
