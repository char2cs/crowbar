package setup

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
)

const (
	maxNameAttempts = 20
	namePrefix      = "chat-"
)

type Namer interface {
	BranchFor(
		repo string,
		requested string,
	) (
		branch string,
		err error,
	)
}

type namer struct {
	git   port.Git
	names port.Names
}

func NewNamer(
	git port.Git,
	names port.Names,
) Namer {
	return &namer{git: git, names: names}
}

func (s *namer) BranchFor(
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
		candidate := namePrefix + s.names.Short()
		if !collides(taken, candidate) {
			return candidate, nil
		}
	}
	return "", problem.Failed(fmt.Sprintf("no free branch name after %d attempts", maxNameAttempts))
}

func (s *namer) branches(repo string) (
	names []string,
	err error,
) {
	result, err := s.git.Run(repo, "branch", "--format=%(refname:short)")
	if err != nil {
		return nil, fmt.Errorf("provision: list branches: %w", err)
	}
	if err = cli.RequireSuccess("branch", result); err != nil {
		return nil, fmt.Errorf("provision: list branches: %w", err)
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

func HintOf(branch string) string {
	return strings.ReplaceAll(branch, "/", "-")
}
