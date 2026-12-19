package server

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/protocol"
)

type waiterResult struct {
	resp protocol.Response
	err  error
}
