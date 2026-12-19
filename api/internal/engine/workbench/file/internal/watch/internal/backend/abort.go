package backend

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func Abort(
	reason error,
	be stream.Backend,
) error {
	if err := be.Close(); err != nil {
		return errors.Join(reason, err)
	}
	return reason
}
