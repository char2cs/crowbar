package folder

import (
	"fmt"
	"path/filepath"
)

func (s *Service) restyle(
	space string,
	m member,
	worktrees []Worktree,
) error {
	if m.Spec.State.Phase != PhaseReady {
		return nil
	}
	locked, err := s.deps.Locks.Locked(m.Spec.Key)
	if err != nil {
		return fmt.Errorf("folder: lock state %s: %w", m.Spec.Key, err)
	}
	next := m.Spec
	next.Style = unlockedStyle(labelled(m.Spec.Style, branchOf(m, worktrees)))
	if locked {
		next.Style = lockedStyle(next.Style)
	}
	return s.apply(space, m.Folder, next)
}

func labelled(
	current Style,
	branch string,
) Style {
	if branch != "" {
		current.Label = branch
	}
	return current
}

func lockedStyle(current Style) Style {
	current.Font = FontMono
	current.TitleFrom = TitleFromLabel
	return current
}

func unlockedStyle(current Style) Style {
	current.Font = FontText
	current.TitleFrom = TitleFromThread
	return current
}

func branchOf(
	m member,
	worktrees []Worktree,
) string {
	if m.owner.Kind == KindPlaceholder {
		return m.owner.Branch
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

func pathOf(m member) (
	path string,
	found bool,
) {
	if m.Spec.Path == nil || *m.Spec.Path == "" {
		return "", false
	}
	return *m.Spec.Path, true
}
