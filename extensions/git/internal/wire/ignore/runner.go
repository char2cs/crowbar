package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type runner struct {
	git Git
}

func NewRunner(git Git) runner {
	return runner{git: git}
}

func (r runner) Run(
	dir string,
	args ...string,
) (
	stdout string,
	err error,
) {
	result, err := r.git.Run(dir, args...)
	if err != nil {
		return "", err
	}
	if err = cli.RequireSuccess("ignored listing", result); err != nil {
		return "", err
	}
	return result.Stdout, nil
}
