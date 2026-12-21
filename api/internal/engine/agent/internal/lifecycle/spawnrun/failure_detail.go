package spawnrun

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

func FailureDetail(
	err error,
) string {
	if reason, ok := protocol.APIFailureReason(err); ok {
		return reason
	}
	var failure *spawnflow.ApiserveFailure
	if errors.As(err, &failure) {
		return failure.Cause.Error()
	}
	return err.Error()
}
