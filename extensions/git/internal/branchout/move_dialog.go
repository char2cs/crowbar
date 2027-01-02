package branchout

import (
	"fmt"
	"slices"
	"strings"

	branchoutcutting "github.com/char2cs/crowbar/extensions/git/internal/branchout/cutting"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/dialog"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/repository"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

const (
	optionsAction = "git.move-to-branch-options"
	checkAction   = "git.move-to-branch-check"
	moveAction    = "git.move-to-branch"

	nameTaken      = "A branch named %s already exists."
	nameNotAllowed = "Git does not allow this name."
	branchLevel    = "/"
)

func (s *branchOut) options(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	owner, listed, err := s.ownerAt(call)
	if err != nil {
		return answer.ActionResult{}, err
	}
	changed, err := s.deps.Changes.Count(call.CWD)
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf("branchout: count changes: %w", err)
	}
	return dialog.Reply(dialog.Options{
		InRepository: checkedOut(owner),
		Repositories: dialog.ChoicesOf(repository.Of(listed, s.deps.Keys)),
		ChangedFiles: changed,
	})
}

func (s *branchOut) check(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	form, err := dialog.DecodeForm(raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	target, err := s.target(call, form.Repository)
	if err != nil {
		return answer.ActionResult{}, err
	}
	reason, err := s.problemOf(target.Root, form.Name)
	if err != nil {
		return answer.ActionResult{}, err
	}
	return dialog.Reply(dialog.Verdict{Problem: reason})
}

func (s *branchOut) problemOf(
	root string,
	name string,
) (
	reason string,
	err error,
) {
	if name == "" {
		return "", nil
	}
	allowed, err := s.allowed(root, name)
	if err != nil {
		return "", err
	}
	if !allowed {
		return nameNotAllowed, nil
	}
	taken, err := s.taken(root, "", name)
	if err != nil {
		return "", err
	}
	if taken {
		return fmt.Sprintf(nameTaken, name), nil
	}
	return s.blockerOf(root, name)
}

func (s *branchOut) allowed(
	root string,
	name string,
) (
	allowed bool,
	err error,
) {
	result, err := s.deps.Git.Run(root, "check-ref-format", "--branch", name)
	if err != nil {
		return false, fmt.Errorf("branchout: check %s: %w", name, err)
	}
	return result.ExitCode == 0 && strings.TrimSpace(result.Stdout) == name, nil
}

func (s *branchOut) blockerOf(
	root string,
	name string,
) (
	reason string,
	err error,
) {
	branches, err := s.branches(root)
	if err != nil {
		return "", err
	}
	index := slices.IndexFunc(branches, func(branch string) bool {
		return strings.HasPrefix(name, branch+branchLevel) || strings.HasPrefix(branch, name+branchLevel)
	})
	if index < 0 {
		return "", nil
	}
	return fmt.Sprintf(nameTaken, branches[index]), nil
}

func (s *branchOut) move(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	form, err := dialog.DecodeForm(raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	return answer.ActionResult{}, s.schedule(call, branchoutcutting.CutValues{Branch: form.Name, Repository: form.Repository})
}
