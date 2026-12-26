package threadview

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

type PendingMoveView struct {
	RequestID string `json:"requestId"`
	Folder    string `json:"folderId,omitempty"`
	Parent    string `json:"parentId,omitempty"`
	Label     string `json:"label,omitempty"`
}

func PendingMoveViewOf(
	source *move.Move,
) *PendingMoveView {
	if source == nil {
		return nil
	}
	return &PendingMoveView{
		RequestID: source.RequestID,
		Folder:    source.To,
		Parent:    source.ParentID,
		Label:     source.Label,
	}
}
