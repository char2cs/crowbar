package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Service interface {
	Actions() map[string]route.ActionFunc
	Events() map[string]route.EventFunc
	BranchOut(
		call invocation.Call,
		args string,
	) (
		outcome answer.ToolOutcome,
		err error,
	)
	Cut(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
	Retry(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
	Changed(
		call invocation.Call,
		_ invocation.Event,
	) error
	SetBranchName(
		call invocation.Call,
		args string,
	) (
		outcome answer.ToolOutcome,
		err error,
	)
}
