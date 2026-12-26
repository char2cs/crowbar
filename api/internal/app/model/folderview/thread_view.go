package folderview

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ThreadView struct {
	Thread       string `json:"thread"`
	Folder       string `json:"folderId,omitempty"`
	ParentThread string `json:"parentThreadId,omitempty"`
	Order        int    `json:"order"`
}

func ThreadViewOf(
	thread string,
	source folder.Placement,
) ThreadView {
	return ThreadView{
		Thread:       thread,
		Folder:       source.Folder,
		ParentThread: source.ParentThread.String(),
		Order:        source.Order,
	}
}
