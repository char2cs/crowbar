package folderview

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type StateView struct {
	Kind      string `json:"kind"`
	Operation string `json:"operation,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

func StateViewOf(
	source folder.State,
) StateView {
	return StateView{
		Kind:      string(source.Kind),
		Operation: source.Operation,
		Reason:    source.Reason,
	}
}
