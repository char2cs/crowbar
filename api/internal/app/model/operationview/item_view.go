package operationview

import (
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type ItemView struct {
	ID    string       `json:"id"`
	Label string       `json:"label"`
	State string       `json:"state"`
	Error *ProblemView `json:"error,omitempty"`
}

func ItemViewOf(
	source operation.Item,
) ItemView {
	return ItemView{
		ID:    source.ID,
		Label: source.Label,
		State: string(source.State),
		Error: ProblemViewOf(source.Error),
	}
}
