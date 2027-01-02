package branchimport

import (
	"errors"
	"fmt"
	"slices"

	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
)

const (
	labelUnreachable = "Couldn't reach the remote to list branches."
	labelNoBranches  = "No branches on the remote."
	labelNoRemote    = "This repository has no remote."
	labelSeparator   = " · "
	labelOneParent   = "creates 1 parent branch"
	labelParents     = "creates %d parent branches"
	iconProtected    = "lock"
	iconImported     = "check"
)

func (s *importer) RemoteBranches(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	owner, owned := folderowner.ParseKey(call.FolderKey)
	if !owned {
		return answer.ActionResult{}, problem.Invalid(reasonNoRepository)
	}
	known, err := s.rosterOf(call.SpaceID, owner.Root)
	if err != nil {
		return answer.ActionResult{}, err
	}
	if known.Unplaced(owner, call.FolderKey) {
		return answer.ActionResult{}, problem.Invalid(reasonNoRepository)
	}
	encoded, err := codec.EncodeJSON(s.choicesFor(owner.Root, known))
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf("branchimport: encode choices: %w", err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}

func (s *importer) choicesFor(
	repo string,
	known plan.Roster,
) (choices []plan.Choice) {
	protected := s.deps.Forge.ProtectedBranches(repo)
	defaultBranch := s.deps.Defaults.DefaultBranch(repo)
	if !slices.Contains(protected, defaultBranch) {
		protected = append(slices.Clone(protected), defaultBranch)
	}
	imported := known.Branches()
	branches, err := s.deps.Remotes.RemoteBranches(repo, protected, imported)
	if errors.Is(err, fault.ErrNoRemote) {
		return []plan.Choice{unavailable(labelNoRemote)}
	}
	if err != nil {
		s.warn(err)
		return []plan.Choice{unavailable(labelUnreachable)}
	}
	if len(branches) == 0 {
		return []plan.Choice{unavailable(labelNoBranches)}
	}
	blocked := slices.Concat(protected, imported)
	base := s.pullBases(repo)
	stop := func(branch string) bool {
		return slices.Contains(blocked, branch)
	}
	for _, branch := range branches {
		parents := len(plan.AncestorsOf(branch.Name, defaultBranch, base, stop))
		choices = append(choices, choiceOf(branch, parents))
	}
	return choices
}

func unavailable(label string) plan.Choice {
	return plan.Choice{Label: label}
}

func choiceOf(
	branch checkout.RemoteBranch,
	parents int,
) plan.Choice {
	switch {
	case branch.Protected:
		return plan.Choice{Value: branch.Name, Label: branch.Name, Icon: pointer(iconProtected)}
	case branch.Imported:
		return plan.Choice{Value: branch.Name, Label: branch.Name, Icon: pointer(iconImported)}
	}
	return plan.Choice{Value: branch.Name, Label: hintedLabel(branch.Name, parents), Enabled: true}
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

const remoteBranchesAction = "git.remote-branches"

func (s *importer) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		plan.DetachAction:    s.Detach,
		remoteBranchesAction: s.RemoteBranches,
	}
}
