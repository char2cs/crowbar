package operationview

import (
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type ProgressView struct {
	Percent *uint8 `json:"percent,omitempty"`
	Text    string `json:"text"`
}

func ProgressViewOf(
	source operation.Progress,
) *ProgressView {
	if source == (operation.Progress{}) {
		return nil
	}
	return &ProgressView{Percent: source.Percent, Text: source.Text}
}
