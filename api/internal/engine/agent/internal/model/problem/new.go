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

func Refused(
	err error,
) bool {
	return problem.Refused(err)
}

func Said(
	err error,
) (
	message string,
	coded bool,
) {
	said := problem.Of(err)
	return said.Message, said.Code != problem.Internal
}

func CodeOf(
	err error,
) Code {
	return problem.CodeOf(err)
}
