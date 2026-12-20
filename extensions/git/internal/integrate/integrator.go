package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Integrator interface {
	Merge(req MergeRequest) (
		result MergeResult,
		err error,
	)
	Reparent(req ReparentRequest) (
		result ReparentResult,
		err error,
	)
	Actions() (
		routes map[string]route.ActionFunc,
		retryFunc route.ActionFunc,
	)
}
