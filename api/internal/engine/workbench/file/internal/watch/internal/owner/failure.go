package owner

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrWatchLimit = errors.New("watch: the OS has no file watches left")

var ErrAlreadyStarted = errors.New("watch: already started")

var ErrClosed = errors.New("watch: closed")

func StartFailure(
	message string,
	err error,
) error {
	if errors.Is(err, ErrWatchLimit) {
		return &problem.Error{Code: problem.WatchLimit, Message: message, Err: err}
	}
	return fmt.Errorf("%s: %w", message, err)
}
