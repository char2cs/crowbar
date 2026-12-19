package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/perform"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/preview"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spawn"
)

type Service interface {
	Actions() map[string]route.ActionFunc
	Slots() map[string]route.SlotFunc
	NewThread(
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
	Slot(call invocation.Call) (
		items []slot.Item,
		err error,
	)
}

type service struct {
	creator spawn.Creator
	retrier retry.Retrier
	slotter preview.Slotter
}

func New(deps setup.Deps) Service {
	builder := craft.New(deps.Git, deps.Worktrees, deps.ParentStarts)
	executor := perform.New(deps.Operations, deps.Upserts, deps.Logger, builder)
	retrier := retry.New(deps.Keys, deps.Allocator, deps.Listing, executor, builder)
	brancher := spawn.NewBrancher(
		deps.Keys,
		setup.NewNamer(deps.Git, deps.Names),
		deps.Allocator,
		deps.Listing,
		executor,
		builder,
	)
	return &service{
		creator: spawn.New(deps.Keys, deps.Importer, retrier, brancher),
		retrier: retrier,
		slotter: preview.New(deps.Keys, deps.Logger, builder),
	}
}

func (s *service) NewThread(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	return s.creator.NewThread(call, raw)
}

func (s *service) Retry(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	return s.retrier.Retry(call, raw)
}

func (s *service) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	return s.slotter.Slot(call)
}
