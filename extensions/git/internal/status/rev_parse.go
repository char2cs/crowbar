package status

import (
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const revParseOp = "rev-parse"

var ErrRevisionNotFound = errors.New("revision not found")

func (r *Reader) RevParse(
	dir string,
	rev string,
) (
	commit string,
	err error,
) {
	out, err := r.git.Run(dir, revParseOp, "--verify", "--quiet", rev)
	if err != nil {
		return "", err
	}
	if out.ExitCode == 1 && strings.TrimSpace(out.Stdout) == "" {
		return "", fmt.Errorf("%s %s: %w", revParseOp, rev, ErrRevisionNotFound)
	}
	if err := cli.RequireSuccess(revParseOp, out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Stdout), nil
}
