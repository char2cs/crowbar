package worktree

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	originPrefix      = "origin/"
	localRefPrefix    = "refs/heads/"
	trackingRefPrefix = "refs/remotes/origin/"
)

type Service struct {
	runner Runner
	logger Logger
	roots  Roots
}

func New(
	runner Runner,
	logger Logger,
	roots Roots,
) *Service {
	return &Service{runner: runner, logger: logger, roots: roots}
}

func (s *Service) run(
	op string,
	cwd string,
	timeout time.Duration,
	args ...string,
) (
	result Result,
	err error,
) {
	result, err = s.runner.Run(Request{Cwd: cwd, Args: args, Timeout: timeout})
	if err != nil {
		return Result{}, fmt.Errorf("worktree: %s: %w", op, err)
	}
	return result, nil
}

func (s *Service) require(
	op string,
	cwd string,
	timeout time.Duration,
	args ...string,
) (
	result Result,
	err error,
) {
	result, err = s.run(op, cwd, timeout, args...)
	if err != nil {
		return Result{}, err
	}
	return result, requireSuccess(op, result)
}

func (s *Service) warn(
	message string,
	err error,
) {
	if err == nil {
		return
	}
	s.logger.Warn("worktree: " + message + ": " + err.Error())
}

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

func (s *Service) owns(path string) bool {
	return slices.ContainsFunc(s.roots(), func(root string) bool {
		return under(path, root)
	})
}

func under(
	path string,
	root string,
) bool {
	if path == "" || root == "" {
		return false
	}
	prefix := strings.TrimRight(filepath.Clean(root), "/") + "/"
	return strings.HasPrefix(filepath.Clean(path), prefix)
}

func samePath(
	first string,
	second string,
) bool {
	return filepath.Clean(first) == filepath.Clean(second)
}
