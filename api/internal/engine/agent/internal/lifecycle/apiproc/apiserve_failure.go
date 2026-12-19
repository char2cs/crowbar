package apiproc

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type ApiserveFailure struct {
	Cause error
}

func (e *ApiserveFailure) Error() string {
	return "lifecycle: spawn runner: api connect: " + e.Cause.Error()
}

func (e *ApiserveFailure) Unwrap() error {
	return e.Cause
}

func FailureDetail(
	err error,
) string {
	if reason, ok := protocol.APIFailureReason(err); ok {
		return reason
	}
	var failure *ApiserveFailure
	if errors.As(err, &failure) {
		return failure.Cause.Error()
	}
	return err.Error()
}
