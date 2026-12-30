package commit

import (
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

type Runner interface {
	Commit(req Request) error
	Stage(req Request) error
	CommitAction(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
	StageAction(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}
