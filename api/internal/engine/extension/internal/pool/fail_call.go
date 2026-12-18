package pool

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func (p *Pool) FailCall(
	_ context.Context,
	trace domain.TraceID,
	reason string,
) (
	err error,
) {
	if !p.cancels.fail(trace, fault.Failed{Reason: reason}) {
		return fault.NotFound{What: "call " + string(trace)}
	}
	return nil
}
