package branchout

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	maxNameAttempts = 20
	namePrefix      = "chat-"
)

func (s *Service) branchFor(
	repo string,
	requested string,
) (
	branch string,
	err error,
) {
	if requested != "" {
		return requested, nil
	}
	taken, err := s.branches(repo)
	if err != nil {
		return "", err
	}
	for range maxNameAttempts {
		candidate := namePrefix + s.deps.Names.Short()
		if !collides(taken, candidate) {
			return candidate, nil
		}
	}
	return "", problem.Failed(fmt.Sprintf("no free branch name after %d attempts", maxNameAttempts))
}

func (s *Service) branches(repo string) (
	names []string,
	err error,
) {
	result, err := s.deps.Git.Run(repo, "branch", "--format=%(refname:short)")
	if err != nil {
		return nil, fmt.Errorf("branchout: list branches: %w", err)
	}
	if err = cli.RequireSuccess("branch", result); err != nil {
		return nil, fmt.Errorf("branchout: list branches: %w", err)
	}
	for line := range strings.SplitSeq(result.Stdout, "\n") {
		if name := strings.TrimSpace(line); name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

func collides(
	taken []string,
	candidate string,
) bool {
	return slices.ContainsFunc(taken, func(name string) bool {
		return name == candidate || strings.HasSuffix(name, "/"+candidate)
	})
}

func hintOf(branch string) string {
	return strings.ReplaceAll(branch, "/", "-")
}
