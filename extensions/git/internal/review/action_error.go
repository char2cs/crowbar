package review

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func asGuest(err error) error {
	var invalid InvalidError
	if errors.As(err, &invalid) {
		return problem.Invalid(invalid.Error())
	}
	var missing NotFoundError
	if errors.As(err, &missing) {
		return problem.Error{Kind: problem.KindNotFound, Message: missing.Error()}
	}
	var conflict ConflictError
	if errors.As(err, &conflict) {
		return problem.Error{Kind: problem.KindConflict, Message: conflict.Error(), Revision: conflict.Revision}
	}
	return err
}
