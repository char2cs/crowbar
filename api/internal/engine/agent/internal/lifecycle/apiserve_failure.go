package lifecycle

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type ApiserveFailure struct {
	cause error
}

func (e *ApiserveFailure) Error() string {
	return "lifecycle: spawn runner: api connect: " + e.cause.Error()
}

func (e *ApiserveFailure) Unwrap() error {
	return e.cause
}

func FailureDetail(
	err error,
) string {
	if reason, ok := protocol.APIFailureReason(err); ok {
		return reason
	}
	var failure *ApiserveFailure
	if errors.As(err, &failure) {
		return failure.cause.Error()
	}
	return err.Error()
}
