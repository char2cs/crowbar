package diff

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

func GuestError(err error) error {
	var invalid InvalidError
	var sideInvalid side.InvalidError
	var notRegular side.NotRegularError
	switch {
	case errors.As(err, &invalid), errors.As(err, &sideInvalid):
		return problem.Invalid(err.Error())
	case errors.As(err, &notRegular):
		return problem.Refused(err.Error())
	}
	return problem.Failed(err.Error())
}
