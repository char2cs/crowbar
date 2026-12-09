package diff

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	defaultLogLimit = 50
	emptyRepoNotice = "does not have any commits yet"
	skipFlag        = "--skip="
	maxCountFlag    = "--max-count="
	formatFlag      = "--format="
	logFormat       = recordSeparatorByte + "%H\n%h\n%s\n%b\n" + fieldSeparatorByte + "%aN\n%aE\n%aI"
)

func (r *Reader) Log(
	dir string,
	limit int,
	skip int,
) (
	commits []Commit,
	err error,
) {
	if limit <= 0 {
		limit = defaultLogLimit
	}
	out, err := r.git.Run(
		dir,
		logOp,
		fmt.Sprintf("%s%d", skipFlag, skip),
		fmt.Sprintf("%s%d", maxCountFlag, limit),
		formatFlag+logFormat,
	)
	if err != nil {
		return nil, fmt.Errorf("diff: log: %w", err)
	}
	if out.ExitCode != 0 && strings.Contains(out.Stderr, emptyRepoNotice) {
		return []Commit{}, nil
	}
	if err = cli.RequireSuccess("diff: log", out); err != nil {
		return nil, err
	}
	return parseCommits(out.Stdout)
}
