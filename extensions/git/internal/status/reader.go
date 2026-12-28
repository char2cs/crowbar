package status

import (
	"io"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type Reader struct {
	git    Git
	logger Logger
	old    *bool
}

func New(
	git Git,
	logger Logger,
) *Reader {
	return &Reader{git: git, logger: logger}
}

const (
	untrackedSetting = "status.showUntrackedFiles"
	untrackedAll     = "all"
	ignoredFlag      = "--ignored"
	matchingFlag     = "--ignored=matching"
	unsetExitCode    = 1

	statusOp           = "status"
	diffOp             = "diff"
	headRevision       = "HEAD"
	everyUntrackedFlag = "--untracked-files=all"
	differsExitCode    = 1
	insertionNoun      = "insertion"
	deletionNoun       = "deletion"
)

func (r *Reader) IgnoredFlag(repo string) (
	flag string,
	err error,
) {
	out, err := r.git.Run(repo, "config", "--get", untrackedSetting)
	if err != nil {
		return "", err
	}
	if out.ExitCode == unsetExitCode {
		return ignoredFlag, nil
	}
	if err := cli.RequireSuccess("config", out); err != nil {
		return "", err
	}
	if strings.TrimSpace(out.Stdout) == untrackedAll {
		return matchingFlag, nil
	}
	return ignoredFlag, nil
}

func (r *Reader) Read(
	dir string,
	base string,
	ignored string,
	each func(entry porcelain.Entry),
) (
	snap porcelain.Snapshot,
	err error,
) {
	scan := porcelain.NewSnapshotScan(each)
	if err = r.scanStatus(dir, scan, ignored); err != nil {
		return porcelain.Snapshot{}, err
	}
	snap = scan.Snapshot()
	point, err := r.ForkPoint(dir, base)
	if err != nil {
		return porcelain.Snapshot{}, err
	}
	snap.HasCommits = point.HasCommits
	if point.Commit == "" {
		return snap, nil
	}
	snap.Added, snap.Deleted, err = r.totals(dir, comparing(point.Commit, snap))
	if err != nil {
		return porcelain.Snapshot{}, err
	}
	return snap, nil
}

func (r *Reader) Work(dir string) (
	work porcelain.Work,
	err error,
) {
	scan := porcelain.NewWorkScan()
	if err = r.scanStatus(dir, scan, everyUntrackedFlag); err != nil {
		return porcelain.Work{}, err
	}
	return scan.Work(), nil
}

func (r *Reader) scanStatus(
	dir string,
	scan io.Writer,
	untracked string,
) error {
	out, err := r.git.Stream(dir, scan, statusOp, "--porcelain=v2", "--branch", untracked, "-z")
	if err != nil {
		return err
	}
	return cli.RequireSuccess(statusOp, out)
}

func (r *Reader) Changed(
	dir string,
	commit string,
) (
	changed bool,
	err error,
) {
	out, err := r.git.Run(dir, diffOp, "--quiet", commit, headRevision, "--")
	if err != nil {
		return false, err
	}
	if out.ExitCode == differsExitCode {
		return true, nil
	}
	return false, cli.RequireSuccess(diffOp, out)
}

func comparing(
	commit string,
	snap porcelain.Snapshot,
) (
	sides []string,
) {
	if snap.Uncommitted {
		return []string{commit}
	}
	return []string{commit, headRevision}
}

func (r *Reader) totals(
	dir string,
	sides []string,
) (
	added int,
	deleted int,
	err error,
) {
	args := append([]string{diffOp, "--shortstat"}, sides...)
	out, err := r.git.Run(dir, append(args, "--")...)
	if err != nil {
		return 0, 0, err
	}
	for part := range strings.SplitSeq(out.Stdout, ",") {
		count, noun, _ := strings.Cut(strings.TrimSpace(part), " ")
		switch {
		case strings.HasPrefix(noun, insertionNoun):
			added = countOf(count)
		case strings.HasPrefix(noun, deletionNoun):
			deleted = countOf(count)
		}
	}
	return added, deleted, nil
}

func countOf(field string) int {
	count, err := strconv.Atoi(field)
	if err != nil {
		return 0
	}
	return count
}
