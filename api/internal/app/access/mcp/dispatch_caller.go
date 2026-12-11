package mcp

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type DispatchCaller struct {
	agent.Caller
	Folder folder.Folder
}
