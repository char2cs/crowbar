package branchout

import (
	"fmt"
	"slices"
	"strings"

	branchoutcutting "github.com/char2cs/crowbar/extensions/git/internal/branchout/cutting"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	branchoutowner "github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/repository"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	scheduledNamed     = "Scheduled: when this turn ends, this conversation continues on a new branch %q."
	scheduledGenerated = "Scheduled: when this turn ends, this conversation continues on a new branch with a " +
		"generated name. Rename it with set_branch_name to a short descriptive one."
)

func (s *branchOut) BranchOut(
	call invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	name, err := rename.DecodeName(args)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	if err = s.schedule(call, branchoutcutting.CutValues{Branch: name}); err != nil {
		return answer.ToolOutcome{}, err
	}
	return answer.ToolOutcome{Result: answer.ToolResult{Text: scheduledText(name)}}, nil
}

func scheduledText(name string) string {
	if name == "" {
		return scheduledGenerated
	}
	return fmt.Sprintf(scheduledNamed, name)
}

const (
	maxNameAttempts = 20
	namePrefix      = "chat-"
)

func (s *branchOut) branchFor(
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

func (s *branchOut) branches(repo string) (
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

const (
	ownsBranch  = "This conversation already has its own branch; rename it with set_branch_name instead"
	needsThread = "a branch needs a thread"
)

func (s *branchOut) schedule(
	call invocation.Call,
	wanted branchoutcutting.CutValues,
) error {
	if call.ThreadID == "" {
		return problem.Invalid(needsThread)
	}
	target, err := s.target(call, wanted.Repository)
	if err != nil {
		return err
	}
	branchThread, err := s.deps.Threads.Get(call.ThreadID)
	if err != nil {
		return fmt.Errorf("branchout: read thread: %w", err)
	}
	if branchThread.PendingMove != "" {
		return nil
	}
	if err = s.requireNoBranch(call); err != nil {
		return err
	}
	return s.request(call, target, wanted.Branch, branchThread)
}

func (s *branchOut) request(
	call invocation.Call,
	target repository.Repository,
	name string,
	branchThread thread.Thread,
) error {
	branch, err := s.branchFor(target.Root, name)
	if err != nil {
		return err
	}
	path, err := s.deps.Allocator.AllocatePath(call.SpaceID, hintOf(branch))
	if err != nil {
		return fmt.Errorf("branchout: allocate path: %w", err)
	}
	values, err := branchoutcutting.CutValues{Branch: branch, Repository: target.Key}.Encode()
	if err != nil {
		return err
	}
	folder := s.deps.Keys.Worktree(target.Root, path)
	if err = s.deps.Threads.Move(call.ThreadID, folder, notice.CutAction, values); err != nil {
		return fmt.Errorf("branchout: queue move: %w", err)
	}
	becoming := notice.Becoming(notice.Wanted{Branch: branch, Repository: target.Key}, branchThread.LastTurn)
	if err = s.deps.Notices.Set(call.ThreadID, becoming.In(call.SpaceID)); err != nil {
		return fmt.Errorf("branchout: set notice: %w", err)
	}
	return nil
}

func (s *branchOut) target(
	call invocation.Call,
	requested string,
) (
	target repository.Repository,
	err error,
) {
	owner, listed, err := s.ownerAt(call)
	if err != nil {
		return repository.Repository{}, err
	}
	if checkedOut(owner) {
		return repository.Repository{Root: owner.Root}, nil
	}
	return repository.Of(listed, s.deps.Keys).Pick(requested)
}

func checkedOut(owner branchoutowner.Owner) bool {
	return owner.Kind == branchoutowner.KindRepo || owner.Kind == branchoutowner.KindWorktree
}

func (s *branchOut) requireNoBranch(call invocation.Call) error {
	specs, err := s.deps.Folders.List(call.SpaceID)
	if err != nil {
		return fmt.Errorf("branchout: list folders: %w", err)
	}
	drawn := slices.ContainsFunc(specs, func(spec record.Spec) bool {
		return spec.ForThread != nil && *spec.ForThread == call.ThreadID
	})
	if drawn {
		return problem.Refused(ownsBranch)
	}
	return nil
}

func (s *branchOut) ownerAt(call invocation.Call) (
	owner branchoutowner.Owner,
	listed []record.Spec,
	err error,
) {
	key := ownedKey(call)
	owner, _ = s.deps.Keys.Parse(key)
	listed, err = s.deps.Folders.List(call.SpaceID)
	if err != nil {
		return branchoutowner.Owner{}, nil, fmt.Errorf("branchout: list folders: %w", err)
	}
	index := slices.IndexFunc(listed, func(spec record.Spec) bool {
		return spec.Key == key
	})
	if index >= 0 {
		owner, _ = s.deps.Keys.Placed(key, listed[index].Path)
	}
	return owner, listed, nil
}

func ownedKey(call invocation.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}

type branchOut struct {
	deps Deps
}

func New(deps Deps) Service {
	return &branchOut{deps: deps}
}
