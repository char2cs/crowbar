package arg

import (
	"errors"

	fault "github.com/char2cs/crowbar/extensions/git/internal/side/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func GuestError(err error) error {
	var invalid InvalidError
	var sideInvalid fault.InvalidError
	var notRegular fault.NotRegularError
	switch {
	case errors.As(err, &invalid), errors.As(err, &sideInvalid):
		return problem.Invalid(err.Error())
	case errors.As(err, &notRegular):
		return problem.Refused(err.Error())
	}
	return problem.Failed(err.Error())
}
