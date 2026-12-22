package server

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/protocol"
)

type waiterResult struct {
	resp protocol.Response
	err  error
}
