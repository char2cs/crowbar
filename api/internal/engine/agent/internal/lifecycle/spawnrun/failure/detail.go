package failure

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

func Detail(
	err error,
) string {
	if reason, ok := protocol.APIFailureReason(err); ok {
		return reason
	}
	var failure *flow.ApiserveFailure
	if errors.As(err, &failure) {
		return failure.Cause.Error()
	}
	return err.Error()
}
