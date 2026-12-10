package pool

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (p *Pool) FailCall(
	_ context.Context,
	trace domain.TraceID,
	reason string,
) (
	err error,
) {
	if !p.cancels.fail(trace, model.Failed{Reason: reason}) {
		return model.NotFound{What: "call " + string(trace)}
	}
	return nil
}
