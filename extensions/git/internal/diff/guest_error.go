package diff

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

func guestError(err error) error {
	var invalid InvalidError
	var sideInvalid side.InvalidError
	var notRegular side.NotRegularError
	switch {
	case errors.As(err, &invalid), errors.As(err, &sideInvalid):
		return guest.Invalid(err.Error())
	case errors.As(err, &notRegular):
		return guest.Refused(err.Error())
	}
	return guest.Failed(err.Error())
}
