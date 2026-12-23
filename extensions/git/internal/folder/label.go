package folder

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

func (s *reconciliation) restyle(
	space string,
	m owner.Member,
	worktrees []repo.Worktree,
) (
	restyled store.Entry,
	err error,
) {
	branch := branchOf(m, worktrees)
	change := func(
		next record.Spec,
	) (
		record.Spec,
		error,
	) {
		return s.styled(next, branch)
	}
	return s.apply(space, m.Entry, change, func() error {
		listed, err := s.deps.Git.Worktrees(m.Owner.Root)
		if err != nil {
			return fmt.Errorf("folder: worktrees %s: %w", m.Owner.Root, err)
		}
		branch = branchOf(m, listed)
		return nil
	})
}

func (s *reconciliation) styled(
	next record.Spec,
	branch string,
) (
	record.Spec,
	error,
) {
	if next.State.Phase != record.PhaseReady {
		return next, nil
	}
	locked, err := s.deps.Locks.Locked(next.Key)
	if err != nil {
		return next, fmt.Errorf("folder: lock state %s: %w", next.Key, err)
	}
	next.Style = unlockedStyle(labelled(next.Style, branch))
	if locked {
		next.Style = lockedStyle(next.Style)
	}
	return next, nil
}

func labelled(
	current record.Style,
	branch string,
) record.Style {
	if branch != "" {
		current.Label = branch
	}
	return current
}

func lockedStyle(current record.Style) record.Style {
	current.Font = record.FontMono
	current.TitleFrom = record.TitleFromLabel
	return current
}

func unlockedStyle(current record.Style) record.Style {
	current.Font = record.FontText
	current.TitleFrom = record.TitleFromThread
	return current
}

func branchOf(
	m owner.Member,
	worktrees []repo.Worktree,
) string {
	if m.Owner.Kind == owner.KindPlaceholder {
		return m.Owner.Branch
	}
	path, found := pathOf(m)
	if !found {
		return ""
	}
	for _, listed := range worktrees {
		if filepath.Clean(listed.Path) == filepath.Clean(path) {
			return listed.Branch
		}
	}
	return ""
}

func pathOf(m owner.Member) (
	path string,
	found bool,
) {
	if m.Spec.Path == nil || *m.Spec.Path == "" {
		return "", false
	}
	return *m.Spec.Path, true
}
