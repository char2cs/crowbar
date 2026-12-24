package failure

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

const notStartedDetail = "The agent could not be started. The log has the details."

func Detail(
	err error,
) string {
	if reason, ok := protocol.APIFailureReason(err); ok {
		return reason
	}
	var neverStarted *flow.NotStarted
	if errors.As(err, &neverStarted) {
		return neverStarted.Detail()
	}
	if said := problem.Of(err); said.Code != problem.Internal {
		return said.Message
	}
	return notStartedDetail
}
