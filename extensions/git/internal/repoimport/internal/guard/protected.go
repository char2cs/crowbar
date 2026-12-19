package guard

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

func (s *Protector) Provision(
	space locale.Space,
	top string,
) error {
	listed, err := s.Deps.Listing.List(space.ID)
	if err != nil {
		return fmt.Errorf("repoimport: list %s: %w", space.ID, err)
	}
	for _, branch := range s.protectedBranches(top) {
		if provisioned(listed, top, branch) {
			continue
		}
		if err := s.provisionBranch(space, top, branch); err != nil {
			s.Deps.Logger.Warn(fmt.Sprintf("repoimport: protected branch %s of %s: %v", branch, top, err))
		}
	}
	return nil
}

func (s *Protector) protectedBranches(top string) []string {
	if branches := s.Deps.Forge.ProtectedBranches(top); len(branches) > 0 {
		return branches
	}
	return []string{s.DefaultBranch(top)}
}

func provisioned(
	listed []folder.Stored,
	top string,
	branch string,
) bool {
	parent := folder.RepoKey(top)
	for _, candidate := range listed {
		spec := candidate.Spec
		if spec.Key == folder.BranchKey(top, branch) {
			return true
		}
		if childLabelled(spec, parent, branch) {
			return true
		}
	}
	return false
}

func (s *Protector) provisionBranch(
	space locale.Space,
	top string,
	branch string,
) error {
	exists, err := s.exists(top, branch)
	if err != nil || !exists {
		return err
	}
	holder, err := s.Deps.Checkouts.ResolveHolder(top, branch)
	if err != nil {
		return fmt.Errorf("resolve holder: %w", err)
	}
	spec, kind, err := s.protectedSpec(space, top, branch, holder)
	if err != nil {
		return err
	}
	return s.place(space.ID, spec, kind)
}

func (s *Protector) exists(
	top string,
	branch string,
) (
	exists bool,
	err error,
) {
	local, err := s.Deps.Branches.HasLocalBranch(top, branch)
	if err != nil || local {
		return local, err
	}
	return s.Deps.Branches.HasTrackingBranch(top, branch)
}

func (s *Protector) place(
	space string,
	spec folder.Spec,
	kind scope.Kind,
) error {
	stored, err := s.Upsert(space, spec, 0)
	if err != nil {
		return err
	}
	err = s.Deps.Locks.SyncProtected(site.Folder{ID: stored.ID, Owner: spec.Key, Kind: kind})
	if err != nil {
		return fmt.Errorf("repoimport: lock %s: %w", spec.Key, err)
	}
	_, err = s.Mint(space, stored)
	return err
}

func lockedStyle(branch string) folder.Style {
	return folder.Style{Label: branch, Font: folder.FontMono, TitleFrom: folder.TitleFromLabel}
}

func hintOf(branch string) string {
	return strings.ReplaceAll(branch, "/", "-")
}

func childLabelled(
	spec folder.Spec,
	parent string,
	branch string,
) bool {
	if spec.Parent == nil {
		return false
	}
	return *spec.Parent == parent && spec.Style.Label == branch
}
