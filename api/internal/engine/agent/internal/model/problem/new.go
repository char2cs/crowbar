package problem

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func New(
	code Code,
	message string,
) *Error {
	return problem.New(code, message)
}
