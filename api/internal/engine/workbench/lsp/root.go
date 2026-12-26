package lsp

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server"
)

type Root = host.Host[*server.Session]
