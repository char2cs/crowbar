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
	if m.Spec.State.Phase != record.PhaseReady {
		return m.Entry, nil
	}
	locked, err := s.deps.Locks.Locked(m.Spec.Key)
	if err != nil {
		return m.Entry, fmt.Errorf("folder: lock state %s: %w", m.Spec.Key, err)
	}
	next := m.Spec
	next.Style = unlockedStyle(labelled(m.Spec.Style, branchOf(m, worktrees)))
	if locked {
		next.Style = lockedStyle(next.Style)
	}
	return s.apply(space, m.Entry, next)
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
