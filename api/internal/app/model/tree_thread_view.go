package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type TreeThreadView struct {
	Thread       string `json:"thread"`
	Folder       string `json:"folderId,omitempty"`
	ParentThread string `json:"parentThreadId,omitempty"`
	Order        int    `json:"order"`
}

func TreeThreadViewOf(
	thread string,
	source folder.Placement,
) TreeThreadView {
	return TreeThreadView{
		Thread:       thread,
		Folder:       source.Folder,
		ParentThread: source.ParentThread.String(),
		Order:        source.Order,
	}
}
