package worktree

import (
	"fmt"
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
	roots  []string
}

func New(
	runner Runner,
	logger Logger,
	roots []string,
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
