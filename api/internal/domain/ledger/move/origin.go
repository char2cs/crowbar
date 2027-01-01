package move

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (m Move) Leaving(
	from *folder.Placement,
) Move {
	if from == nil {
		return m
	}
	m.FromFolder, m.FromParentID, m.FromOrder = from.Folder, from.ParentThread.String(), new(from.Order)
	return m
}

func (m Move) Origin() *folder.Placement {
	if m.FromOrder == nil {
		return nil
	}
	return &folder.Placement{Folder: m.FromFolder, ParentThread: thread.ID(m.FromParentID), Order: *m.FromOrder}
}
