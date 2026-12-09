package worktree

import "strings"

const refMissingExitCode = 1

func (s *Service) HasLocalBranch(
	repo string,
	branch string,
) (
	exists bool,
	err error,
) {
	return s.refExists("local branch exists", repo, localRefPrefix+branch)
}

func (s *Service) HasTrackingBranch(
	repo string,
	branch string,
) (
	exists bool,
	err error,
) {
	return s.refExists("remote tracking branch exists", repo, trackingRefPrefix+branch)
}

func (s *Service) HasRemoteBranch(
	repo string,
	branch string,
) bool {
	result, err := s.require("remote branch exists", repo, TimeoutRemoteCheck, "ls-remote", "--heads", "origin", branch)
	return err == nil && strings.TrimSpace(result.Stdout) != ""
}

func (s *Service) OnRemote(
	repo string,
	branch string,
) (
	onRemote bool,
	err error,
) {
	tracking, err := s.HasTrackingBranch(repo, branch)
	if err != nil {
		return false, err
	}
	return tracking || s.HasRemoteBranch(repo, branch), nil
}

func (s *Service) refExists(
	op string,
	repo string,
	ref string,
) (
	exists bool,
	err error,
) {
	result, err := s.run(op, repo, 0, "show-ref", "--verify", "--quiet", ref)
	if err != nil {
		return false, err
	}
	if result.ExitCode == refMissingExitCode {
		return false, nil
	}
	return result.ExitCode == 0, requireSuccess(op, result)
}
