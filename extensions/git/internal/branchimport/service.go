package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	intake "github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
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
