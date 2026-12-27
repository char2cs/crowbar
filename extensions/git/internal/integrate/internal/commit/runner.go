package commit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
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
