package spawn

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/style"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
)

func (s *Creator) NewThread(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	if call.RetryOf != "" {
		return s.Retry(call, raw)
	}
	values, err := where.DecodeValues(raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	switch values.Where {
	case where.Worktree:
		return s.inWorktree(call)
	case where.NewBranch:
		return s.onNewBranch(call, values.Name)
	case where.Import:
		return s.onImport(call, values)
	}
	return answer.ActionResult{}, problem.Invalid("unknown destination " + string(values.Where))
}

func (s *Creator) inWorktree(call invocation.Call) (
	result answer.ActionResult,
	err error,
) {
	owner, found := s.Owner(call.FolderKey)
	if !found || owner.Kind == lineage.KindPlaceholder {
		return answer.ActionResult{}, problem.Invalid("this row has no worktree")
	}
	return where.FolderResult(call.FolderKey)
}

func (s *Creator) onImport(
	call invocation.Call,
	values where.Values,
) (
	result answer.ActionResult,
	err error,
) {
	if values.Remote == "" {
		return answer.ActionResult{}, problem.Invalid("pick a branch to import")
	}
	key, err := s.Deps.Importer.Import(call, intake.ImportRequest{Branch: values.Remote, Lock: values.Lock})
	if err != nil {
		return answer.ActionResult{}, err
	}
	return where.FolderResult(key)
}

func (s *Creator) onNewBranch(
	call invocation.Call,
	name string,
) (
	result answer.ActionResult,
	err error,
) {
	if call.PendingThreadID == "" {
		return answer.ActionResult{}, problem.Invalid("a new branch needs a pending thread")
	}
	owner, found := s.Owner(call.FolderKey)
	if !found || owner.Kind == lineage.KindPlaceholder {
		return answer.ActionResult{}, problem.Invalid("this row cannot start a branch")
	}
	parent, err := s.ParentAt(setup.DirOf(owner))
	if err != nil {
		return answer.ActionResult{}, err
	}
	branch, path, err := s.target(call, owner.Root, name)
	if err != nil {
		return answer.ActionResult{}, err
	}
	key := s.Deps.Keys.Worktree(owner.Root, path)
	err = s.Execute(trial.Attempt{
		Space:    call.SpaceID,
		Repo:     owner.Root,
		Branch:   branch,
		Parent:   parent,
		Strategy: trial.StrategyCreate,
		Spec: spec.Spec{
			Key:       key,
			Parent:    &call.FolderKey,
			Path:      &path,
			Style:     worktreeStyle(branch),
			ForThread: &call.PendingThreadID,
		},
	})
	if err != nil {
		return answer.ActionResult{}, err
	}
	return where.FolderResult(key)
}

func (s *Creator) target(
	call invocation.Call,
	repo string,
	name string,
) (
	branch string,
	path string,
	err error,
) {
	if name == "" {
		pending, found, err := s.pendingWorktree(call)
		if err != nil {
			return "", "", err
		}
		if found {
			return pending.Style.Label, *pending.Path, nil
		}
	}
	branch, err = s.BranchFor(repo, name)
	if err != nil {
		return "", "", err
	}
	path, err = s.Deps.Allocator.AllocatePath(call.SpaceID, setup.HintOf(branch))
	if err != nil {
		return "", "", fmt.Errorf("provision: allocate path: %w", err)
	}
	return branch, path, nil
}

func (s *Creator) pendingWorktree(call invocation.Call) (
	specValue spec.Spec,
	found bool,
	err error,
) {
	specs, err := s.Deps.Listing.List(call.SpaceID)
	if err != nil {
		return spec.Spec{}, false, fmt.Errorf("provision: list folders: %w", err)
	}
	for _, listed := range specs {
		if pendingFor(listed, call) {
			return listed, true, nil
		}
	}
	return spec.Spec{}, false, nil
}

func pendingFor(
	spec spec.Spec,
	call invocation.Call,
) bool {
	if spec.Path == nil || spec.Parent == nil {
		return false
	}
	if spec.ForThread == nil {
		return false
	}
	return *spec.Parent == call.FolderKey && *spec.ForThread == call.PendingThreadID
}

func worktreeStyle(branch string) style.Style {
	return style.Style{Font: style.FontText, Label: branch, TitleFrom: style.TitleFromThread}
}
