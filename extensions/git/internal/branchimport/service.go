package branchimport

import (
	intake "github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/route"
)

type Service interface {
	Actions() map[string]route.ActionFunc
	Import(
		call invocation.Call,
		request intake.ImportRequest,
	) (
		key string,
		err error,
	)
	Detach(
		call invocation.Call,
		_ string,
	) (
		result answer.ActionResult,
		err error,
	)
	RemoteBranches(
		call invocation.Call,
		_ string,
	) (
		result answer.ActionResult,
		err error,
	)
}
