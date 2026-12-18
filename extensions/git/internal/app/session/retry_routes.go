package session

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

const (
	ActionRetry    = "git.retry"
	unknownRetry   = "retry state names no known operation"
	unreadableKind = "retry state is not readable: "
)

type RetryRoutes struct {
	byKind map[string]guest.ActionFunc
}

func NewRetryRoutes(
	provisionRetry guest.ActionFunc,
	integrateRetry guest.ActionFunc,
	discardRetry guest.ActionFunc,
) RetryRoutes {
	return RetryRoutes{byKind: map[string]guest.ActionFunc{
		provision.RetryKind: provisionRetry,
		integrate.RetryKind: integrateRetry,
		request.RetryKind:   discardRetry,
	}}
}

func (r RetryRoutes) Retry(
	call guest.Call,
	values string,
) (
	result guest.ActionResult,
	err error,
) {
	var state retryKind
	if err = guest.DecodeJSON([]byte(call.RetryState), &state); err != nil {
		return guest.ActionResult{}, guest.Invalid(unreadableKind + err.Error())
	}
	handler, found := r.byKind[state.Kind]
	if !found {
		return guest.ActionResult{}, guest.Invalid(unknownRetry)
	}
	return handler(call, values)
}
