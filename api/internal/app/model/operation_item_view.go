package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type OperationItemView struct {
	ID    string                `json:"id"`
	Label string                `json:"label"`
	State string                `json:"state"`
	Error *OperationProblemView `json:"error,omitempty"`
}

func OperationItemViewOf(
	source operation.Item,
) OperationItemView {
	return OperationItemView{
		ID:    source.ID,
		Label: source.Label,
		State: string(source.State),
		Error: OperationProblemViewOf(source.Error),
	}
}
