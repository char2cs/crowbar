package discard

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func actionError(err error) error {
	var risk WorkAtRiskError
	if errors.As(err, &risk) {
		return problem.WorkAtRisk(risk.Total().Summary())
	}
	var refused RefusedError
	if errors.As(err, &refused) {
		return problem.Refused(refused.Reason)
	}
	var busy BusyError
	if errors.As(err, &busy) {
		return problem.Refused(busy.Error())
	}
	var missing NotFoundError
	if errors.As(err, &missing) {
		return problem.Error{Kind: problem.KindNotFound, Message: missing.Error()}
	}
	if errors.Is(err, ErrWorking) {
		return problem.Refused(ErrWorking.Error())
	}
	return err
}
