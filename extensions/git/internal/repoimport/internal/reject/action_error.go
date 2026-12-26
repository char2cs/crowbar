package reject

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func ActionError(err error) error {
	var refused RefusedError
	if errors.As(err, &refused) {
		return problem.Refused(refused.Reason)
	}
	return err
}
