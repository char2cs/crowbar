package app

import (
	"encoding/json"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

const (
	ActionRetry    = "git.retry"
	unknownRetry   = "retry state names no known operation"
	unreadableKind = "retry state is not readable: "
)

type retryKind struct {
	Kind string `json:"kind"`
}

type retryRoutes struct {
	byKind map[string]guest.ActionFunc
}

func newRetryRoutes(
	provisionRetry guest.ActionFunc,
	integrateRetry guest.ActionFunc,
	discardRetry guest.ActionFunc,
) retryRoutes {
	return retryRoutes{byKind: map[string]guest.ActionFunc{
		provision.RetryKind: provisionRetry,
		integrate.RetryKind: integrateRetry,
		discard.RetryKind:   discardRetry,
	}}
}

func (r retryRoutes) Retry(
	call guest.Call,
	values string,
) (
	result guest.ActionResult,
	err error,
) {
	var state retryKind
	if err = json.Unmarshal([]byte(call.RetryState), &state); err != nil {
		return guest.ActionResult{}, guest.Invalid(unreadableKind + err.Error())
	}
	handler, found := r.byKind[state.Kind]
	if !found {
		return guest.ActionResult{}, guest.Invalid(unknownRetry)
	}
	return handler(call, values)
}
