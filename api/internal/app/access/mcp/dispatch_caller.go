package mcp

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type DispatchCaller struct {
	ThreadID   string
	SpaceID    string
	ProviderID string
	Folder     folder.Folder
}
