package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type FolderStateView struct {
	Kind      string `json:"kind"`
	Operation string `json:"operation,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

func FolderStateViewOf(
	source folder.State,
) FolderStateView {
	return FolderStateView{
		Kind:      string(source.Kind),
		Operation: source.Operation,
		Reason:    source.Reason,
	}
}
