package worktree

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

const (
	realTopOp  = "resolve real top"
	gitDirName = ".git"
)

func (s *Service) Spelled(
	repo string,
	root string,
	path string,
) (
	spelled string,
	err error,
) {
	if root == "" || owner.Inside(root, path) {
		return path, nil
	}
	result, err := s.require(realTopOp, root, 0,
		"--git-dir="+filepath.Join(repo, gitDirName), "--work-tree=.", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return rebased(strings.TrimRight(result.Stdout, "\n"), root, path), nil
}

func rebased(
	from string,
	to string,
	path string,
) string {
	relative, err := filepath.Rel(from, path)
	outside := err != nil || !owner.Inside(from, path)
	if outside {
		return path
	}
	return filepath.Join(to, relative)
}

func (s *Service) spaceRoot() string {
	roots := s.roots()
	if len(roots) == 0 {
		return ""
	}
	return roots[0]
}

func (s *Service) asStored(
	repo string,
	entries []checkout.Entry,
) []checkout.Entry {
	if len(entries) == 0 {
		return entries
	}
	if !inGitDir(entries[0].Path) {
		s.claim(entries, repo)
	}
	s.claimOwned(repo, entries[1:])
	return entries
}

func inGitDir(path string) bool {
	return slices.Contains(strings.Split(filepath.ToSlash(path), "/"), gitDirName)
}

func (s *Service) claimOwned(
	repo string,
	linked []checkout.Entry,
) {
	if len(linked) == 0 {
		return
	}
	owned, err := s.owned()
	if err != nil {
		s.warn("owned worktrees", err)
		return
	}
	unclaimed := namesOutside(linked, append(owned, repo))
	for _, stored := range owned {
		if slices.Contains(unclaimed, filepath.Base(stored)) {
			s.claim(linked, stored)
		}
	}
}

func namesOutside(
	entries []checkout.Entry,
	stored []string,
) (
	names []string,
) {
	for _, entry := range entries {
		if !holds(stored, entry.Path) {
			names = append(names, filepath.Base(entry.Path))
		}
	}
	return names
}

func holds(
	stored []string,
	path string,
) bool {
	return slices.ContainsFunc(stored, func(candidate string) bool { return samePath(candidate, path) })
}

func (s *Service) claim(
	entries []checkout.Entry,
	stored string,
) {
	if indexOfPath(entries, stored) >= 0 {
		return
	}
	resolved, found := s.realTop(stored)
	if !found {
		return
	}
	if at := indexOfPath(entries, resolved); at >= 0 {
		entries[at].Path = stored
	}
}

func indexOfPath(
	entries []checkout.Entry,
	path string,
) int {
	return slices.IndexFunc(entries, func(entry checkout.Entry) bool { return samePath(entry.Path, path) })
}

func (s *Service) realTop(dir string) (
	top string,
	found bool,
) {
	exists, err := s.paths.Exists(dir)
	if err != nil || !exists {
		s.warn(realTopOp+" of "+dir, err)
		return "", false
	}
	result, err := s.run(realTopOp, dir, 0, "rev-parse", "--show-toplevel")
	if err != nil {
		s.warn(realTopOp+" of "+dir, err)
		return "", false
	}
	top = strings.TrimRight(result.Stdout, "\n")
	return top, result.ExitCode == 0 && top != ""
}
