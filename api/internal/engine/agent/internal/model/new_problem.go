package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func NewProblem(
	code ProblemCode,
	message string,
) *ProblemError {
	return problem.New(code, message)
}
