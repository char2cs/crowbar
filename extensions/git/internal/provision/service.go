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
	creator spawn.Creator
	retrier retry.Retrier
	slotter preview.Slotter
}

func New(deps setup.Deps) *Service {
	session := setup.NewSession(deps)
	builder := craft.New(session)
	executor := perform.New(session, builder)
	retrier := retry.New(session, executor, builder)
	return &Service{
		creator: spawn.New(session, executor, retrier, builder),
		retrier: retrier,
		slotter: preview.New(session, builder),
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
	return s.retrier.Retry(call, raw)
}

func (s *Service) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	return s.slotter.Slot(call)
}
