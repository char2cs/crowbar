package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type OperationProblemView struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func OperationProblemViewOf(
	source *problem.Problem,
) *OperationProblemView {
	if source == nil {
		return nil
	}
	return &OperationProblemView{Code: string(source.Code), Message: source.Message}
}
