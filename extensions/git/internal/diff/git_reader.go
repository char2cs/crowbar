package diff

import (
	"fmt"
	"io"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/command"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/excerpt"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/listing"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/untracked"
)

type gitReader struct {
	listing.Lister
	git port.Streams
}

func New(git port.Streams) Reader {
	return &gitReader{Lister: listing.New(git), git: git}
}

const (
	defaultLogLimit = 50
	emptyRepoNotice = "does not have any commits yet"
	skipFlag        = "--skip="
	maxCountFlag    = "--max-count="
	formatFlag      = "--format="
	logFormat       = commit.RecordSeparatorByte + "%H\n%h\n%s\n%b\n" + commit.FieldSeparatorByte + "%aN\n%aE\n%aI"
)

func (r *gitReader) Log(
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
		command.LogOp,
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

const (
	missingPath   = "path is required"
	gitDiff       = "git diff"
	patchFailed   = "diff: file patch"
	widerFailed   = "diff: file patch with wider context"
	excerptFailed = "diff: lines of a file"
)

func (r *gitReader) Patch(
	dir string,
	ref string,
	path string,
	oldPath string,
	span hunk.Span,
) (
	patch hunk.Patch,
	err error,
) {
	window := hunk.NewWindow(span)
	tracked, err := r.readFile(window, dir, ref, path, oldPath)
	if err != nil {
		return hunk.Patch{}, fmt.Errorf("%s: %w", patchFailed, err)
	}
	patch = window.Patch()
	complete := tracked && !patch.Truncated
	if !complete || !hunk.SingleFromTop(patch.Text) {
		return patch, nil
	}
	same := hunk.NewSameText(patch.Text)
	if err = r.stream(same, dir, command.Patch(command.WiderFlag, ref, specsOf(path, oldPath)...)); err != nil {
		return hunk.Patch{}, fmt.Errorf("%s: %w", widerFailed, err)
	}
	patch.Whole = same.Same()
	return patch, nil
}

func (r *gitReader) Excerpt(
	dir string,
	ref string,
	path string,
	oldPath string,
	place excerpt.Place,
) (
	lines excerpt.Excerpt,
	err error,
) {
	reading := excerpt.New(place)
	if _, err = r.readFile(reading, dir, ref, path, oldPath); err != nil {
		return excerpt.Excerpt{}, fmt.Errorf("%s: %w", excerptFailed, err)
	}
	return reading.Excerpt(), nil
}

func (r *gitReader) readFile(
	reading untracked.Target,
	dir string,
	ref string,
	path string,
	oldPath string,
) (
	tracked bool,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return false, err
	}
	if path == "" {
		return false, arg.InvalidError{Reason: missingPath}
	}
	if err = r.stream(reading, dir, command.Patch(command.ContextFlag, ref, specsOf(path, oldPath)...)); err != nil {
		return false, err
	}
	if reading.Started() || strings.Contains(ref, command.RangeMarker) {
		return true, nil
	}
	return false, untracked.Patch(r.git, reading, dir, path)
}

func (r *gitReader) stream(
	reading io.Writer,
	dir string,
	args []string,
) error {
	out, err := r.git.Stream(dir, reading, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess(gitDiff, out)
}

func specsOf(
	path string,
	oldPath string,
) (
	specs []string,
) {
	specs = []string{command.LiteralPathspec + path}
	if oldPath == "" {
		return specs
	}
	return append(specs, command.LiteralPathspec+oldPath)
}
