package spawn

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/perform"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
)

func (s *spawner) NewBranch(
	call invocation.Call,
	name string,
) (
	result answer.ActionResult,
	err error,
) {
	if call.PendingThreadID == "" {
		return answer.ActionResult{}, problem.Invalid("a new branch needs a pending thread")
	}
	owner, found, err := s.rows.OwnerAt(call.SpaceID, call.FolderKey)
	if err != nil {
		return answer.ActionResult{}, err
	}
	if !found || owner.Kind == lineage.KindPlaceholder {
		return answer.ActionResult{}, problem.Invalid("this row cannot start a branch")
	}
	parent, err := s.builder.ParentAt(setup.DirOf(owner))
	if err != nil {
		return answer.ActionResult{}, err
	}
	branch, path, err := s.target(call, owner.Root, name)
	if err != nil {
		return answer.ActionResult{}, err
	}
	key := s.keys.Worktree(owner.Root, path)
	err = s.executor.Execute(trial.Attempt{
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

func (s *spawner) pending(
	call invocation.Call,
	name string,
) (
	branch string,
	path string,
	found bool,
	err error,
) {
	if name != "" {
		return "", "", false, nil
	}
	stored, found, err := s.pendingWorktree(call)
	if err != nil || !found {
		return "", "", false, err
	}
	return stored.Style.Label, *stored.Path, true, nil
}

func (s *spawner) target(
	call invocation.Call,
	repo string,
	name string,
) (
	branch string,
	path string,
	err error,
) {
	branch, path, reused, err := s.pending(call, name)
	if err != nil || reused {
		return branch, path, err
	}
	branch, err = s.namer.BranchFor(repo, name)
	if err != nil {
		return "", "", err
	}
	path, err = s.allocator.AllocatePath(call.SpaceID, setup.HintOf(branch))
	if err != nil {
		return "", "", fmt.Errorf("provision: allocate path: %w", err)
	}
	return branch, path, nil
}

func (s *spawner) pendingWorktree(call invocation.Call) (
	specValue spec.Spec,
	found bool,
	err error,
) {
	specs, err := s.listing.List(call.SpaceID)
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
	listed spec.Spec,
	call invocation.Call,
) bool {
	if listed.Path == nil || listed.Parent == nil {
		return false
	}
	if listed.ForThread == nil {
		return false
	}
	return *listed.Parent == call.FolderKey && *listed.ForThread == call.PendingThreadID
}

func worktreeStyle(branch string) style.Style {
	return style.Style{Font: style.FontText, Label: branch, TitleFrom: style.TitleFromThread}
}

type spawner struct {
	keys      lineage.Keys
	rows      setup.Rows
	namer     setup.Namer
	allocator port.Allocator
	listing   spec.Listing
	executor  perform.Executor
	builder   craft.Builder
}

func NewBrancher(
	keys lineage.Keys,
	rows setup.Rows,
	namer setup.Namer,
	allocator port.Allocator,
	listing spec.Listing,
	executor perform.Executor,
	builder craft.Builder,
) Brancher {
	return &spawner{
		keys:      keys,
		rows:      rows,
		namer:     namer,
		allocator: allocator,
		listing:   listing,
		executor:  executor,
		builder:   builder,
	}
}
