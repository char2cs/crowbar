package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	discardrisk "github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Service interface {
	Actions() map[string]route.ActionFunc
	Retry(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
	Discard(req request.Request) error
	Remove(req request.RepoRequest) error
	RemoveDone(req request.RepoRequest) error
	WorkAtRisk(req request.CountRequest) (
		total discardrisk.Risk,
		err error,
	)
	Answer(req request.CountRequest) (
		answer discardrisk.Answer,
		err error,
	)
	Label(
		space string,
		key string,
	) (
		label string,
		err error,
	)
}
