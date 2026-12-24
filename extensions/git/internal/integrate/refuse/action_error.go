package refuse

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func ActionError(err error) error {
	var refused Error
	if errors.As(err, &refused) {
		return problem.Refused(refused.Reason)
	}
	var locked LockedError
	if errors.As(err, &locked) {
		return problem.Conflict(locked.Reason)
	}
	var busy BusyError
	if errors.As(err, &busy) {
		return problem.Refused(busy.Error())
	}
	var invalid veto.InvalidStrategyError
	if errors.As(err, &invalid) {
		return problem.Invalid(invalid.Error())
	}
	var failed *cli.GitError
	if errors.As(err, &failed) {
		return problem.Failed(failed.Detail())
	}
	return err
}
