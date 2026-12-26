package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/perform"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/preview"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
)

type provisionService struct {
	creator spawn.Creator
	retrier retry.Retrier
	slotter preview.Slotter
}

func (s *provisionService) Retry(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	return s.retrier.Retry(call, raw)
}

func New(deps setup.Deps) Service {
	rows := setup.NewRows(deps.Keys, deps.Listing)
	builder := craft.New(deps.Git, deps.Worktrees, deps.ParentStarts)
	executor := perform.New(deps.Operations, deps.Upserts, deps.Logger, builder)
	retrier := retry.New(deps.Keys, rows, deps.Allocator, deps.Listing, executor, builder, deps.Worktrees)
	brancher := spawn.NewBrancher(
		deps.Keys,
		rows,
		setup.NewNamer(deps.Git, deps.Names),
		deps.Allocator,
		deps.Listing,
		executor,
		builder,
	)
	return &provisionService{
		creator: spawn.New(rows, deps.Importer, retrier, brancher),
		retrier: retrier,
		slotter: preview.New(rows, deps.Logger, builder),
	}
}
