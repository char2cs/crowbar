package model

import (
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

type ThreadPendingMoveView struct {
	RequestID string `json:"requestId"`
	Folder    string `json:"folderId,omitempty"`
	Parent    string `json:"parentId,omitempty"`
	Label     string `json:"label,omitempty"`
}

func ThreadPendingMoveViewOf(
	source *ledgermove.Move,
) *ThreadPendingMoveView {
	if source == nil {
		return nil
	}
	return &ThreadPendingMoveView{
		RequestID: source.RequestID,
		Folder:    source.To,
		Parent:    source.ParentID,
		Label:     source.Label,
	}
}
