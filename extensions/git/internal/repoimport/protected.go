package repoimport

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func (s *Service) provision(
	space Space,
	top string,
) error {
	listed, err := s.deps.Listing.List(space.ID)
	if err != nil {
		return fmt.Errorf("repoimport: list %s: %w", space.ID, err)
	}
	for _, branch := range s.protectedBranches(top) {
		if provisioned(listed, top, branch) {
			continue
		}
		if err := s.provisionBranch(space, top, branch); err != nil {
			s.deps.Logger.Warn(fmt.Sprintf("repoimport: protected branch %s of %s: %v", branch, top, err))
		}
	}
	return nil
}

func (s *Service) protectedBranches(top string) []string {
	if branches := s.deps.Forge.ProtectedBranches(top); len(branches) > 0 {
		return branches
	}
	return []string{s.defaultBranch(top)}
}

func provisioned(
	listed []store.Stored,
	top string,
	branch string,
) bool {
	parent := owner.RepoKey(top)
	for _, candidate := range listed {
		spec := candidate.Spec
		if spec.Key == owner.BranchKey(top, branch) {
			return true
		}
		if childLabelled(spec, parent, branch) {
			return true
		}
	}
	return false
}

func (s *Service) provisionBranch(
	space Space,
	top string,
	branch string,
) error {
	exists, err := s.exists(top, branch)
	if err != nil || !exists {
		return err
	}
	holder, err := s.deps.Checkouts.ResolveHolder(top, branch)
	if err != nil {
		return fmt.Errorf("resolve holder: %w", err)
	}
	spec, kind, err := s.protectedSpec(space, top, branch, holder)
	if err != nil {
		return err
	}
	return s.place(space.ID, spec, kind)
}

func (s *Service) exists(
	top string,
	branch string,
) (
	exists bool,
	err error,
) {
	local, err := s.deps.Branches.HasLocalBranch(top, branch)
	if err != nil || local {
		return local, err
	}
	return s.deps.Branches.HasTrackingBranch(top, branch)
}

func (s *Service) place(
	space string,
	spec record.Spec,
	kind lock.Kind,
) error {
	stored, err := s.upsert(space, spec, 0)
	if err != nil {
		return err
	}
	err = s.deps.Locks.SyncProtected(lock.Folder{ID: stored.ID, Owner: spec.Key, Kind: kind})
	if err != nil {
		return fmt.Errorf("repoimport: lock %s: %w", spec.Key, err)
	}
	_, err = s.mint(space, stored)
	return err
}

func lockedStyle(branch string) record.Style {
	return record.Style{Label: branch, Font: record.FontMono, TitleFrom: record.TitleFromLabel}
}

func hintOf(branch string) string {
	return strings.ReplaceAll(branch, "/", "-")
}

func childLabelled(
	spec record.Spec,
	parent string,
	branch string,
) bool {
	if spec.Parent == nil {
		return false
	}
	return *spec.Parent == parent && spec.Style.Label == branch
}
