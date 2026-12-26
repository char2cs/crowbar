package relay

import (
	"errors"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var errSpaceGone = errors.New("delivery: the space of the fact is gone")

func settle(
	err error,
) error {
	if refused(err) || errors.Is(err, errSpaceGone) {
		return nil
	}
	return err
}

func refused(
	err error,
) bool {
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) {
		code := problem.CodeOf(err)
		return code == problem.Forbidden || code == problem.NeedsApproval
	}
	return !slices.ContainsFunc(joined.Unwrap(), failed)
}

func failed(
	err error,
) bool {
	return !refused(err)
}
