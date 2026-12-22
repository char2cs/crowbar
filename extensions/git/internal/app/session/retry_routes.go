package session

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	retrystate "github.com/char2cs/crowbar/extensions/git/internal/integrate/retrystate"
	trial "github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
)

const (
	ActionRetry    = "git.retry"
	unknownRetry   = "retry state names no known operation"
	unreadableKind = "retry state is not readable: "
)

func NewRetryRoutes(
	provisionRetry route.ActionFunc,
	integrateRetry route.ActionFunc,
	discardRetry route.ActionFunc,
) route.ActionFunc {
	byKind := map[string]route.ActionFunc{
		trial.RetryKind:   provisionRetry,
		retrystate.Kind:   integrateRetry,
		request.RetryKind: discardRetry,
	}
	return func(
		call invocation.Call,
		values string,
	) (
		result answer.ActionResult,
		err error,
	) {
		if call.RetryState == "" {
			return provisionRetry(call, values)
		}
		var state retryKind
		if err = codec.DecodeJSON([]byte(call.RetryState), &state); err != nil {
			return answer.ActionResult{}, problem.Invalid(unreadableKind + err.Error())
		}
		handler, found := byKind[state.Kind]
		if !found {
			return answer.ActionResult{}, problem.Invalid(unknownRetry)
		}
		return handler(call, values)
	}
}
