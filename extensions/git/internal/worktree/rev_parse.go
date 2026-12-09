package worktree

import "strings"

const missingRevExitCode = 1

func (s *Service) revParse(
	dir string,
	rev string,
) (
	sha string,
	err error,
) {
	result, err := s.run("rev-parse", dir, 0, "rev-parse", "--verify", "--quiet", rev)
	if err != nil {
		return "", err
	}
	if result.ExitCode == missingRevExitCode && strings.TrimSpace(result.Stdout) == "" {
		return "", &BranchNotFoundError{Ref: rev}
	}
	if err = requireSuccess("rev-parse", result); err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}
