package guard

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/store"
)

func (s *protector) Provision(
	space locale.Space,
	top string,
) error {
	listed, err := s.listing.List(space.ID)
	if err != nil {
		return fmt.Errorf("repoimport: list %s: %w", space.ID, err)
	}
	for _, branch := range s.selector.Branches(top) {
		if provisioned(listed, top, branch) {
			continue
		}
		if err := s.provisionBranch(space, top, branch); err != nil {
			s.logger.Warn(fmt.Sprintf("repoimport: protected branch %s of %s: %v", branch, top, err))
		}
	}
	return nil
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
	exists, err := s.selector.Exists(top, branch)
	if err != nil || !exists {
		return err
	}
	spec, kind, err := s.specs.Spec(space, top, branch)
	if err != nil {
		return err
	}
	return s.place(space.ID, spec, kind)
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
	err = s.locks.SyncProtected(site.Folder{ID: stored.ID, Owner: spec.Key, Kind: kind})
	if err != nil {
		return fmt.Errorf("repoimport: lock %s: %w", spec.Key, err)
	}
	_, err = s.creator.Mint(space, stored)
	return err
}

func lockedStyle(branch string) folder.Style {
	return folder.Style{Label: branch, Font: folder.FontMono, TitleFrom: folder.TitleFromLabel}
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
	listing  folder.Listing
	logger   store.Logger
	locks    store.Locks
	selector Selector
	specs    Specs
	creator  mint.Creator
}

func New(
	listing folder.Listing,
	logger store.Logger,
	locks store.Locks,
	selector Selector,
	specs Specs,
	creator mint.Creator,
) Protector {
	return &protector{
		listing:  listing,
		logger:   logger,
		locks:    locks,
		selector: selector,
		specs:    specs,
		creator:  creator,
	}
}
