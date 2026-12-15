package discard

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func actionError(err error) error {
	var risk WorkAtRiskError
	if errors.As(err, &risk) {
		return guest.WorkAtRisk(risk.Total().Summary())
	}
	var refused RefusedError
	if errors.As(err, &refused) {
		return guest.Refused(refused.Reason)
	}
	var busy BusyError
	if errors.As(err, &busy) {
		return guest.Refused(busy.Error())
	}
	var missing NotFoundError
	if errors.As(err, &missing) {
		return guest.Error{Kind: guest.KindNotFound, Message: missing.Error()}
	}
	if errors.Is(err, ErrWorking) {
		return guest.Refused(ErrWorking.Error())
	}
	return err
}
