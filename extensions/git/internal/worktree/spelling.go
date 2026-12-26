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
	real, err := s.rootTop(repo, root)
	if err != nil {
		return "", err
	}
	return rebased(real, root, path), nil
}

func (s *Service) rootTop(
	repo string,
	root string,
) (
	top string,
	err error,
) {
	if known, asked := s.tops[root]; asked {
		return known, nil
	}
	if failure, asked := s.failures[repo]; asked {
		return "", failure
	}
	result, err := s.require(realTopOp, root, 0,
		"--git-dir="+filepath.Join(repo, gitDirName), "--work-tree=.", "rev-parse", "--show-toplevel")
	if err != nil {
		s.failures[repo] = err
		return "", err
	}
	s.tops[root] = strings.TrimRight(result.Stdout, "\n")
	return s.tops[root], nil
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
		s.claim(entries, repo, nil)
	}
	s.claimStored(repo, entries[1:])
	return entries
}

func inGitDir(path string) bool {
	return slices.Contains(strings.Split(filepath.ToSlash(path), "/"), gitDirName)
}

func (s *Service) claimStored(
	repo string,
	linked []checkout.Entry,
) {
	if len(linked) == 0 {
		return
	}
	stored, err := s.owned.Stored(repo)
	if err != nil {
		s.warn("stored worktrees", err)
		return
	}
	known := append(slices.Clone(stored), repo)
	matched := !slices.ContainsFunc(linked, func(entry checkout.Entry) bool { return !holds(known, entry.Path) })
	if matched {
		return
	}
	for _, path := range stored {
		s.claim(linked, path, known)
	}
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
	exact []string,
) {
	if indexOfPath(entries, stored) >= 0 {
		return
	}
	resolved, found := s.realTop(stored)
	if !found {
		return
	}
	at := indexOfPath(entries, resolved)
	if at >= 0 && !holds(exact, entries[at].Path) {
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
	if known, asked := s.stored[dir]; asked {
		return known, known != ""
	}
	top, found = s.askTop(dir)
	if !found {
		top = ""
	}
	s.stored[dir] = top
	return top, found
}

func (s *Service) askTop(dir string) (
	top string,
	found bool,
) {
	exists, err := s.paths.Exists(dir)
	if err != nil || !exists {
		s.warn(realTopOp+" of "+dir, err)
		return "", false
	}
	result, err := s.run(realTopOp, dir, 0, "rev-parse", "--show-toplevel", "--show-prefix")
	if err != nil {
		s.warn(realTopOp+" of "+dir, err)
		return "", false
	}
	top, prefix, _ := strings.Cut(result.Stdout, "\n")
	isTop := result.ExitCode == 0 && strings.Trim(prefix, "\n") == ""
	return top, isTop && top != ""
}
