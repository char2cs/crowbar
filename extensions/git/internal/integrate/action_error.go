package integrate

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func actionError(err error) error {
	var refused RefusedError
	if errors.As(err, &refused) {
		return guest.Refused(refused.Reason)
	}
	var locked LockedError
	if errors.As(err, &locked) {
		return guest.Conflict(locked.Reason)
	}
	var busy BusyError
	if errors.As(err, &busy) {
		return guest.Refused(busy.Error())
	}
	var invalid lock.InvalidStrategyError
	if errors.As(err, &invalid) {
		return guest.Invalid(invalid.Error())
	}
	return err
}
