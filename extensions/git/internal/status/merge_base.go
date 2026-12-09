package status

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

func (r *Reader) MergeBase(
	dir string,
	a string,
	b string,
) (
	commit string,
	err error,
) {
	out, err := r.git.Run(dir, mergeBaseOp, a, b)
	if err != nil {
		return "", err
	}
	if err := cli.RequireSuccess(mergeBaseOp, out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Stdout), nil
}
