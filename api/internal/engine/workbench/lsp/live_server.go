package lsp

import "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"

type liveServer interface {
	manager.Server
	manager.Messenger
	manager.Executor
	manager.Restorer
}
