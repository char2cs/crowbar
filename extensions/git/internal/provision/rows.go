package provision

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/perform"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
)

type rows struct {
	keys      lineage.Keys
	allocator port.Allocator
	executor  perform.Executor
}

func NewRowMaker(deps setup.Deps) RowMaker {
	builder := craft.New(deps.Git, deps.Worktrees, deps.ParentStarts)
	return &rows{
		keys:      deps.Keys,
		allocator: deps.Allocator,
		executor:  perform.New(deps.Operations, deps.Upserts, deps.Logger, builder),
	}
}

func (r *rows) Make(
	space string,
	repo string,
	branch string,
	base string,
) (
	path string,
	err error,
) {
	path, err = r.allocator.AllocatePath(space, setup.HintOf(branch))
	if err != nil {
		return "", fmt.Errorf("provision: allocate path: %w", err)
	}
	parent := owner.RepoKey(repo)
	err = r.executor.Execute(trial.Attempt{
		Space:    space,
		Repo:     repo,
		Branch:   branch,
		Parent:   lineage.Parent{Branch: base},
		Strategy: trial.StrategyCreate,
		Spec: spec.Spec{
			Key:    r.keys.Worktree(repo, path),
			Parent: &parent,
			Path:   &path,
			Style:  style.Style{Font: style.FontText, Label: branch, TitleFrom: style.TitleFromThread},
		},
	})
	return path, err
}
