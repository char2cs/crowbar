package manager

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
)

type entry[S launch.Server] struct {
	srv  S
	refs int
}
