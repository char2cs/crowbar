package failure

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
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
	if said, coded := problem.Said(err); coded {
		return said
	}
	return notStartedDetail
}

func BeforeLaunch(
	err error,
) error {
	var neverStarted *flow.NotStarted
	kept := err == nil || errors.As(err, &neverStarted) ||
		errors.Is(err, context.Canceled) || errors.Is(err, protocol.ErrApidriverSessionLost)
	if kept {
		return err
	}
	return flow.NewNotStarted(problem.AgentNotStarted, Detail(err), err)
}
