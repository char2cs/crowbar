package craft

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const missingExitCode = 1

func (s *builder) BranchAt(dir string) (
	branch string,
	err error,
) {
	result, err := s.session.Deps.Git.Run(dir, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("provision: current branch: %w", err)
	}
	if result.ExitCode == missingExitCode {
		return "", nil
	}
	if err = cli.RequireSuccess("symbolic-ref", result); err != nil {
		return "", fmt.Errorf("provision: current branch: %w", err)
	}
	return strings.TrimSpace(result.Stdout), nil
}

func (s *builder) revision(
	repo string,
	rev string,
) (
	sha string,
	err error,
) {
	result, err := s.session.Deps.Git.Run(repo, "rev-parse", "--verify", "--quiet", rev)
	if err != nil {
		return "", fmt.Errorf("provision: resolve %s: %w", rev, err)
	}
	if result.ExitCode == missingExitCode {
		return "", nil
	}
	if err = cli.RequireSuccess("rev-parse", result); err != nil {
		return "", fmt.Errorf("provision: resolve %s: %w", rev, err)
	}
	return strings.TrimSpace(result.Stdout), nil
}

func (s *builder) tip(
	repo string,
	branch string,
) (
	sha string,
	err error,
) {
	return s.revision(repo, "refs/heads/"+branch)
}

func (s *builder) adopted(
	repo string,
	path string,
	branch string,
) (
	adopted bool,
	err error,
) {
	result, err := s.session.Deps.Git.Run(repo, "-C", path, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return false, fmt.Errorf("provision: inspect %s: %w", path, err)
	}
	return result.ExitCode == 0 && strings.TrimSpace(result.Stdout) == branch, nil
}
