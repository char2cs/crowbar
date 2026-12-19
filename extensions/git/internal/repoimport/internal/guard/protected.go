package guard

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
)

func (s *protector) Provision(
	space locale.Space,
	top string,
) error {
	listed, err := s.session.Deps.Listing.List(space.ID)
	if err != nil {
		return fmt.Errorf("repoimport: list %s: %w", space.ID, err)
	}
	for _, branch := range s.protectedBranches(top) {
		if provisioned(listed, top, branch) {
			continue
		}
		if err := s.provisionBranch(space, top, branch); err != nil {
			s.session.Deps.Logger.Warn(fmt.Sprintf("repoimport: protected branch %s of %s: %v", branch, top, err))
		}
	}
	return nil
}

func (s *protector) protectedBranches(top string) []string {
	if branches := s.session.Deps.Forge.ProtectedBranches(top); len(branches) > 0 {
		return branches
	}
	return []string{s.session.DefaultBranch(top)}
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

func (s *protector) provisionBranch(
	space locale.Space,
	top string,
	branch string,
) error {
	exists, err := s.exists(top, branch)
	if err != nil || !exists {
		return err
	}
	holder, err := s.session.Deps.Checkouts.ResolveHolder(top, branch)
	if err != nil {
		return fmt.Errorf("resolve holder: %w", err)
	}
	spec, kind, err := s.protectedSpec(space, top, branch, holder)
	if err != nil {
		return err
	}
	return s.place(space.ID, spec, kind)
}

func (s *protector) exists(
	top string,
	branch string,
) (
	exists bool,
	err error,
) {
	local, err := s.session.Deps.Branches.HasLocalBranch(top, branch)
	if err != nil || local {
		return local, err
	}
	return s.session.Deps.Branches.HasTrackingBranch(top, branch)
}

func (s *protector) place(
	space string,
	spec folder.Spec,
	kind scope.Kind,
) error {
	stored, err := s.creator.Upsert(space, spec, 0)
	if err != nil {
		return err
	}
	err = s.session.Deps.Locks.SyncProtected(site.Folder{ID: stored.ID, Owner: spec.Key, Kind: kind})
	if err != nil {
		return fmt.Errorf("repoimport: lock %s: %w", spec.Key, err)
	}
	_, err = s.creator.Mint(space, stored)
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

type protector struct {
	session *setup.Session
	creator mint.Creator
}

func New(
	session *setup.Session,
	creator mint.Creator,
) Protector {
	return &protector{session: session, creator: creator}
}
