package diff

import (
	"fmt"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	diffcache "github.com/char2cs/crowbar/extensions/git/internal/diff/cache"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"strings"
)

type Reader struct {
	git      port.Git
	counts   diffcache.Cache[map[string]summary.Count]
	outlines diffcache.Cache[[]scan.FileOutline]
}

func New(git port.Git) *Reader {
	return &Reader{git: git}
}

const (
	defaultLogLimit = 50
	emptyRepoNotice = "does not have any commits yet"
	skipFlag        = "--skip="
	maxCountFlag    = "--max-count="
	formatFlag      = "--format="
	logFormat       = commit.RecordSeparatorByte + "%H\n%h\n%s\n%b\n" + commit.FieldSeparatorByte + "%aN\n%aE\n%aI"
)

func (r *Reader) Log(
	dir string,
	limit int,
	skip int,
) (
	commits []commit.Commit,
	err error,
) {
	if limit <= 0 {
		limit = defaultLogLimit
	}
	out, err := r.git.Run(
		dir,
		arg.LogOp,
		fmt.Sprintf("%s%d", skipFlag, skip),
		fmt.Sprintf("%s%d", maxCountFlag, limit),
		formatFlag+logFormat,
	)
	if err != nil {
		return nil, fmt.Errorf("diff: log: %w", err)
	}
	if out.ExitCode != 0 && strings.Contains(out.Stderr, emptyRepoNotice) {
		return []commit.Commit{}, nil
	}
	if err = cli.RequireSuccess("diff: log", out); err != nil {
		return nil, err
	}
	return commit.ParseCommits(out.Stdout)
}

const missingPath = "path is required"

func (r *Reader) Patch(
	dir string,
	ref string,
	path string,
	maxLines int,
) (
	patch hunk.Patch,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return hunk.Patch{}, err
	}
	if path == "" {
		return hunk.Patch{}, arg.InvalidError{Reason: missingPath}
	}
	out, err := r.git.Run(dir, arg.DiffOp, arg.RenameFlag, arg.ContextFlag, ref, arg.PathsFollow, arg.LiteralPathspec+path)
	if err != nil {
		return hunk.Patch{}, fmt.Errorf("diff: file patch: %w", err)
	}
	if err = cli.RequireSuccess("diff: file patch", out); err != nil {
		return hunk.Patch{}, err
	}
	return hunk.WindowOf(out.Stdout, maxLines), nil
}
