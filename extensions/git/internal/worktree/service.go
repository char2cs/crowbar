package worktree

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

const (
	originPrefix      = "origin/"
	localRefPrefix    = "refs/heads/"
	trackingRefPrefix = "refs/remotes/origin/"
)

type Service struct {
	runner   port.Runner
	logger   port.Logger
	roots    port.Roots
	owned    Ownership
	paths    port.Paths
	tops     map[string]string
	failures map[string]error
	stored   map[string]string
}

func New(
	runner port.Runner,
	logger port.Logger,
	roots port.Roots,
	owned Ownership,
	paths port.Paths,
) *Service {
	return &Service{
		runner:   runner,
		logger:   logger,
		roots:    roots,
		owned:    owned,
		paths:    paths,
		tops:     map[string]string{},
		failures: map[string]error{},
		stored:   map[string]string{},
	}
}

func (s *Service) Forget() {
	clear(s.tops)
	clear(s.failures)
	clear(s.stored)
}

func (s *Service) run(
	op string,
	cwd string,
	timeout time.Duration,
	args ...string,
) (
	result port.Result,
	err error,
) {
	result, err = s.runner.Run(port.Request{Cwd: cwd, Args: args, Timeout: timeout})
	if err != nil {
		return port.Result{}, fmt.Errorf("worktree: %s: %w", op, err)
	}
	return result, nil
}

func (s *Service) require(
	op string,
	cwd string,
	timeout time.Duration,
	args ...string,
) (
	result port.Result,
	err error,
) {
	result, err = s.run(op, cwd, timeout, args...)
	if err != nil {
		return port.Result{}, err
	}
	return result, fault.RequireSuccess(op, result)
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
		return "", &fault.BranchNotFoundError{Ref: rev}
	}
	if err = fault.RequireSuccess("rev-parse", result); err != nil {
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
