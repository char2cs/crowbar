package operationview

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type ProblemView struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Extension string `json:"extension,omitempty"`
}

func ProblemViewOf(
	source *problem.Problem,
) *ProblemView {
	if source == nil {
		return nil
	}
	return &ProblemView{Code: string(source.Code), Message: source.Message, Extension: source.Extension}
}
