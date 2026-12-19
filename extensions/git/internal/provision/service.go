package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/perform"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/preview"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spawn"
)

type Service struct {
	creator *spawn.Creator
	slotter *preview.Slotter
}

func New(deps setup.Deps) *Service {
	builder := &craft.Builder{Session: setup.NewSession(deps)}
	return &Service{
		creator: &spawn.Creator{Retrier: &retry.Retrier{Executor: &perform.Executor{Builder: builder}}},
		slotter: &preview.Slotter{Builder: builder},
	}
}

func (s *Service) NewThread(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	return s.creator.NewThread(call, raw)
}

func (s *Service) Retry(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	return s.creator.Retry(call, raw)
}

func (s *Service) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	return s.slotter.Slot(call)
}
