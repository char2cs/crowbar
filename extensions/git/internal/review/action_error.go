package review

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func asGuest(err error) error {
	var invalid InvalidError
	if errors.As(err, &invalid) {
		return guest.Invalid(invalid.Error())
	}
	var missing NotFoundError
	if errors.As(err, &missing) {
		return guest.Error{Kind: guest.KindNotFound, Message: missing.Error()}
	}
	var conflict ConflictError
	if errors.As(err, &conflict) {
		return guest.Error{Kind: guest.KindConflict, Message: conflict.Error(), Revision: conflict.Revision}
	}
	return err
}
