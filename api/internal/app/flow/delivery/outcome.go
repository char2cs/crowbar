package delivery

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func settle(
	err error,
) error {
	if err != nil && problem.CodeOf(err) == problem.Forbidden {
		return nil
	}
	return err
}
