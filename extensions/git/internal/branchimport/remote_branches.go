package branchimport

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	labelUnreachable = "Couldn't reach the remote to list branches."
	labelNoBranches  = "No branches on the remote."
	labelSeparator   = " · "
	labelOneParent   = "creates 1 parent branch"
	labelParents     = "creates %d parent branches"
	iconProtected    = "lock"
	iconImported     = "check"
)

func (s *Service) RemoteBranches(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	owner, owned := folder.ParseKey(call.FolderKey)
	if !owned || owner.Kind == folder.KindPlaceholder {
		return answer.ActionResult{}, problem.Invalid(reasonNoRepository)
	}
	known, err := s.rosterOf(call.SpaceID, owner.Root)
	if err != nil {
		return answer.ActionResult{}, err
	}
	encoded, err := codec.EncodeJSON(s.choicesFor(owner.Root, known))
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf("branchimport: encode choices: %w", err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}

func (s *Service) choicesFor(
	repo string,
	known roster,
) (choices []choice) {
	protected := s.deps.Forge.ProtectedBranches(repo)
	defaultBranch := s.deps.Defaults.DefaultBranch(repo)
	if !slices.Contains(protected, defaultBranch) {
		protected = append(slices.Clone(protected), defaultBranch)
	}
	imported := known.branches()
	branches, err := s.deps.Remotes.RemoteBranches(repo, protected, imported)
	if err != nil {
		s.warn(err)
		return []choice{unavailable(labelUnreachable)}
	}
	if len(branches) == 0 {
		return []choice{unavailable(labelNoBranches)}
	}
	blocked := slices.Concat(protected, imported)
	base := s.pullBases(repo)
	stop := func(branch string) bool {
		return slices.Contains(blocked, branch)
	}
	for _, branch := range branches {
		parents := len(ancestorsOf(branch.Name, defaultBranch, base, stop))
		choices = append(choices, choiceOf(branch, parents))
	}
	return choices
}

func unavailable(label string) choice {
	return choice{Label: label}
}

func choiceOf(
	branch worktree.RemoteBranch,
	parents int,
) choice {
	switch {
	case branch.Protected:
		return choice{Value: branch.Name, Label: branch.Name, Icon: pointer(iconProtected)}
	case branch.Imported:
		return choice{Value: branch.Name, Label: branch.Name, Icon: pointer(iconImported)}
	}
	return choice{Value: branch.Name, Label: hintedLabel(branch.Name, parents), Enabled: true}
}

func hintedLabel(
	name string,
	parents int,
) string {
	switch parents {
	case 0:
		return name
	case 1:
		return name + labelSeparator + labelOneParent
	}
	return name + labelSeparator + fmt.Sprintf(labelParents, parents)
}

func pointer(value string) *string {
	return &value
}
