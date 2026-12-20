package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	combine "github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	reparent "github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"
)

type Integrator interface {
	Merge(req combine.MergeRequest) (
		result combine.MergeResult,
		err error,
	)
	Reparent(req reparent.Request) (
		result reparent.Result,
		err error,
	)
	Actions() (
		routes map[string]route.ActionFunc,
		retryFunc route.ActionFunc,
	)
}
