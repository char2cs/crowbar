package repoimport

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func actionError(err error) error {
	var refused RefusedError
	if errors.As(err, &refused) {
		return guest.Refused(refused.Reason)
	}
	return err
}
