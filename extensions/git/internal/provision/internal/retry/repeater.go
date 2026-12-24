package retry

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/perform"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

func (s *repeater) Retry(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	if call.RetryOf == "" {
		return answer.ActionResult{}, problem.Invalid("retry needs the folder to repair")
	}
	stored, err := s.stored(call.SpaceID, call.RetryOf)
	if err != nil {
		return answer.ActionResult{}, err
	}
	state, err := trial.DecodeRetryState(call.RetryState)
	if err != nil {
		return answer.ActionResult{}, err
	}
	prepared, err := s.prepare(call.SpaceID, stored, state)
	if err != nil {
		return answer.ActionResult{}, err
	}
	prepared.Space = call.SpaceID
	path, err := s.pathFor(call, prepared)
	if err != nil {
		return answer.ActionResult{}, err
	}
	prepared.Spec.Path = &path
	if err = s.executor.Execute(prepared); err != nil {
		return answer.ActionResult{}, err
	}
	return where.FolderResult(stored.Key)
}

func (s *repeater) pathFor(
	call invocation.Call,
	attempt trial.Attempt,
) (
	path string,
	err error,
) {
	holder, err := s.holders.ResolveHolder(attempt.Repo, attempt.Branch)
	if err != nil {
		return "", fmt.Errorf("provision: resolve holder of %s: %w", attempt.Branch, err)
	}
	stored := attempt.Spec.Path
	if stored != nil && sameDir(holder, *stored) {
		return *stored, nil
	}
	if attempt.State == (trial.RetryState{}) {
		if err = refuseHeld(call.SpaceRoot, attempt.Branch, holder); err != nil {
			return "", err
		}
	}
	if stored != nil {
		return *stored, nil
	}
	path, err = s.allocator.AllocatePath(call.SpaceID, setup.HintOf(attempt.Branch))
	if err != nil {
		return "", fmt.Errorf("provision: allocate path: %w", err)
	}
	return path, nil
}

func sameDir(
	holder checkout.Holder,
	path string,
) bool {
	return holder.Kind != checkout.Free && filepath.Clean(holder.Path) == filepath.Clean(path)
}

func refuseHeld(
	spaceRoot string,
	branch string,
	holder checkout.Holder,
) error {
	switch {
	case holder.Kind == checkout.Free:
		return nil
	case holder.Retryable():
		return problem.Failed(checkout.ReasonHeldManaged)
	case !holder.Detachable(spaceRoot):
		return problem.Failed(checkout.ReasonHeldOutside)
	}
	return problem.Failed(fmt.Sprintf(checkout.ReasonHeldAt, branch, holder.Path))
}

func (s *repeater) prepare(
	space string,
	stored spec.Spec,
	state trial.RetryState,
) (
	prepared trial.Attempt,
	err error,
) {
	owner, found := setup.OwnerOf(s.keys, stored.Key)
	if !found || owner.Kind == lineage.KindRepo {
		return trial.Attempt{}, problem.Invalid("this row cannot be retried")
	}
	prepared = trial.Attempt{Repo: owner.Root, Spec: stored, State: state, Strategy: trial.StrategyConverge, Branch: state.Branch}
	if state == (trial.RetryState{}) {
		prepared.Strategy = trial.StrategyExisting
		prepared.Branch = stored.Style.Label
	}
	if owner.Kind == lineage.KindPlaceholder && stored.Path == nil {
		prepared.Strategy = trial.StrategyExisting
		prepared.Branch = owner.Branch
	}
	if prepared.Branch == "" {
		return trial.Attempt{}, problem.Invalid("no branch recorded for this retry")
	}
	prepared.Parent, err = s.parentOf(space, stored.Parent)
	return prepared, err
}

func (s *repeater) parentOf(
	space string,
	key *string,
) (
	parent lineage.Parent,
	err error,
) {
	if key == nil {
		return lineage.Parent{}, nil
	}
	owner, found, err := s.rows.OwnerAt(space, *key)
	if err != nil {
		return lineage.Parent{}, err
	}
	if !found || owner.Kind == lineage.KindPlaceholder {
		return lineage.Parent{}, nil
	}
	return s.builder.ParentAt(setup.DirOf(owner))
}

func (s *repeater) stored(
	space string,
	key string,
) (
	specValue spec.Spec,
	err error,
) {
	specs, err := s.listing.List(space)
	if err != nil {
		return spec.Spec{}, fmt.Errorf("provision: list folders: %w", err)
	}
	for _, listed := range specs {
		if listed.Key == key {
			return listed, nil
		}
	}
	return spec.Spec{}, problem.Error{Kind: problem.KindNotFound, Message: "no folder " + key}
}

type repeater struct {
	keys      lineage.Keys
	rows      setup.Rows
	allocator port.Allocator
	listing   spec.Listing
	executor  perform.Executor
	builder   craft.Builder
	holders   Holders
}

func New(
	keys lineage.Keys,
	rows setup.Rows,
	allocator port.Allocator,
	listing spec.Listing,
	executor perform.Executor,
	builder craft.Builder,
	holders Holders,
) Retrier {
	return &repeater{keys: keys, rows: rows, allocator: allocator, listing: listing, executor: executor, builder: builder, holders: holders}
}
