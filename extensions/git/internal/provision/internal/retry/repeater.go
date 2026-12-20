package retry

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/perform"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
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
	prepared, err := s.prepare(stored, state)
	if err != nil {
		return answer.ActionResult{}, err
	}
	prepared.Space = call.SpaceID
	path, err := s.allocator.AllocatePath(call.SpaceID, setup.HintOf(prepared.Branch))
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf("provision: allocate path: %w", err)
	}
	prepared.Spec.Path = &path
	if err = s.executor.Execute(prepared); err != nil {
		return answer.ActionResult{}, err
	}
	return where.FolderResult(stored.Key)
}

func (s *repeater) prepare(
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
	if owner.Kind == lineage.KindPlaceholder {
		prepared.Strategy = trial.StrategyExisting
		prepared.Branch = owner.Branch
	}
	if prepared.Branch == "" {
		return trial.Attempt{}, problem.Invalid("no branch recorded for this retry")
	}
	prepared.Parent, err = s.parentOf(stored.Parent)
	return prepared, err
}

func (s *repeater) parentOf(key *string) (
	parent lineage.Parent,
	err error,
) {
	if key == nil {
		return lineage.Parent{}, nil
	}
	owner, found := setup.OwnerOf(s.keys, *key)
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
	allocator port.Allocator
	listing   spec.Listing
	executor  perform.Executor
	builder   craft.Builder
}

func New(
	keys lineage.Keys,
	allocator port.Allocator,
	listing spec.Listing,
	executor perform.Executor,
	builder craft.Builder,
) Retrier {
	return &repeater{keys: keys, allocator: allocator, listing: listing, executor: executor, builder: builder}
}
