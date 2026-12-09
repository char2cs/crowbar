package provision

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) Retry(
	call guest.Call,
	_ string,
) (
	result guest.ActionResult,
	err error,
) {
	if call.RetryOf == "" {
		return guest.ActionResult{}, guest.Invalid("retry needs the folder to repair")
	}
	stored, err := s.stored(call.SpaceID, call.RetryOf)
	if err != nil {
		return guest.ActionResult{}, err
	}
	state, err := decodeRetryState(call.RetryState)
	if err != nil {
		return guest.ActionResult{}, err
	}
	prepared, err := s.prepare(stored, state)
	if err != nil {
		return guest.ActionResult{}, err
	}
	prepared.space = call.SpaceID
	path, err := s.deps.Allocator.AllocatePath(call.SpaceID, hintOf(prepared.branch))
	if err != nil {
		return guest.ActionResult{}, fmt.Errorf("provision: allocate path: %w", err)
	}
	prepared.spec.Path = &path
	if err = s.execute(prepared); err != nil {
		return guest.ActionResult{}, err
	}
	return folderResult(stored.Key)
}

func (s *Service) prepare(
	stored Spec,
	state RetryState,
) (
	prepared attempt,
	err error,
) {
	owner, found := s.owner(stored.Key)
	if !found || owner.Kind == KindRepo {
		return attempt{}, guest.Invalid("this row cannot be retried")
	}
	prepared = attempt{repo: owner.Root, spec: stored, state: state, strategy: strategyConverge, branch: state.Branch}
	if owner.Kind == KindPlaceholder {
		prepared.strategy = strategyExisting
		prepared.branch = owner.Branch
	}
	if prepared.branch == "" {
		return attempt{}, guest.Invalid("no branch recorded for this retry")
	}
	prepared.parent, err = s.parentOf(stored.Parent)
	return prepared, err
}

func (s *Service) parentOf(key *string) (
	parent Parent,
	err error,
) {
	if key == nil {
		return Parent{}, nil
	}
	owner, found := s.owner(*key)
	if !found || owner.Kind == KindPlaceholder {
		return Parent{}, nil
	}
	return s.parentAt(dirOf(owner))
}

func (s *Service) stored(
	space string,
	key string,
) (
	spec Spec,
	err error,
) {
	specs, err := s.deps.Listing.List(space)
	if err != nil {
		return Spec{}, fmt.Errorf("provision: list folders: %w", err)
	}
	for _, listed := range specs {
		if listed.Key == key {
			return listed, nil
		}
	}
	return Spec{}, guest.Error{Kind: guest.KindNotFound, Message: "no folder " + key}
}
