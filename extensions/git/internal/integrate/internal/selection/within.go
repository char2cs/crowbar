package selection

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
)

const longestPath = 1 << 16

func within(
	git repo.Git,
	dir string,
	asked pathSet,
	op string,
	args ...string,
) (
	found pathSet,
	err error,
) {
	found = pathSet{}
	names := output.NewRecords(longestPath, func(name []byte) error {
		if path := string(name); asked.has(path) {
			found[path] = struct{}{}
		}
		return nil
	})
	result, err := git.Stream(dir, names, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return found, cli.RequireSuccess(op, result)
}
