package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
)

const (
	ActionRetry    = "git.retry"
	unknownRetry   = "retry state names no known operation"
	unreadableKind = "retry state is not readable: "
)

type retryRoutes struct {
	byKind map[string]route.ActionFunc
}

func newRetryRoutes(
	provisionRetry route.ActionFunc,
	integrateRetry route.ActionFunc,
	discardRetry route.ActionFunc,
) retryRoutes {
	return retryRoutes{byKind: map[string]route.ActionFunc{
		trial.RetryKind:     provisionRetry,
		lifecycle.RetryKind: integrateRetry,
		discard.RetryKind:   discardRetry,
	}}
}

func (r retryRoutes) Retry(
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	var state retryKind
	if err = codec.DecodeJSON([]byte(call.RetryState), &state); err != nil {
		return answer.ActionResult{}, problem.Invalid(unreadableKind + err.Error())
	}
	handler, found := r.byKind[state.Kind]
	if !found {
		return answer.ActionResult{}, problem.Invalid(unknownRetry)
	}
	return handler(call, values)
}
