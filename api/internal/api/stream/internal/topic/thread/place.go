package thread

import (
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Place struct {
	Folder       string `json:"folderId,omitempty"`
	ParentThread string `json:"parentThreadId,omitempty"`
	Order        int    `json:"order"`
}

func placeOf(
	from folderview.ThreadView,
	to *folder.Placement,
) *Place {
	if to == nil {
		return nil
	}
	if to.Order != folder.NoPosition {
		return &Place{Folder: to.Folder, ParentThread: to.ParentThread.String(), Order: max(0, to.Order)}
	}
	kept := to.KeepingParent(folder.Placement{ParentThread: domainthread.ID(from.ParentThread)})
	return &Place{Folder: kept.Folder, ParentThread: kept.ParentThread.String()}
}
