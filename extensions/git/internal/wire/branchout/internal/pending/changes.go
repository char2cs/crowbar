package pending

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port/survey"
)

type changes struct {
	git    port.Git
	status Status
}

func New(
	git port.Git,
	status Status,
) survey.Changes {
	return changes{git: git, status: status}
}

func (c changes) Count(dir string) (
	files int,
	err error,
) {
	if dir == "" {
		return 0, nil
	}
	inside, err := c.git.Run(dir, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return 0, fmt.Errorf("branchout: look at %s: %w", dir, err)
	}
	if inside.ExitCode != 0 {
		return 0, nil
	}
	work, err := c.status.Work(dir)
	if err != nil {
		return 0, fmt.Errorf("branchout: status of %s: %w", dir, err)
	}
	return work.Uncommitted, nil
}
