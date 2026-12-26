package status

import (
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

func (r *Reader) Read(
	dir string,
	base string,
) (
	snap porcelain.Snapshot,
	err error,
) {
	ignored, err := r.IgnoredFlag(dir)
	if err != nil {
		return porcelain.Snapshot{}, err
	}
	return r.ReadWith(dir, base, ignored)
}

const (
	untrackedSetting = "status.showUntrackedFiles"
	untrackedAll     = "all"
	ignoredFlag      = "--ignored"
	matchingFlag     = "--ignored=matching"
	unsetExitCode    = 1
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

func (r *Reader) ReadWith(
	dir string,
	base string,
	ignored string,
) (
	snap porcelain.Snapshot,
	err error,
) {
	out, err := r.git.Run(dir, "status", "--porcelain=v2", "--branch", ignored, "-z")
	if err != nil {
		return porcelain.Snapshot{}, err
	}
	if err := cli.RequireSuccess("status", out); err != nil {
		return porcelain.Snapshot{}, err
	}
	snap = porcelain.ParseStatus(out.Stdout)
	point, err := r.ForkPoint(dir, base)
	if err != nil {
		return porcelain.Snapshot{}, err
	}
	snap.HasCommits = point.HasCommits
	snap.Added, snap.Deleted, err = r.numstat(dir, point.Commit)
	if err != nil {
		return porcelain.Snapshot{}, err
	}
	return snap, nil
}

func (r *Reader) numstat(
	dir string,
	commit string,
) (
	added int,
	deleted int,
	err error,
) {
	if commit == "" {
		return 0, 0, nil
	}
	out, err := r.git.Run(dir, "diff", "--numstat", commit)
	if err != nil {
		return 0, 0, err
	}
	if out.ExitCode != 0 {
		return 0, 0, nil
	}
	added, deleted = sumNumstat(out.Stdout)
	return added, deleted, nil
}

func sumNumstat(output string) (
	added int,
	deleted int,
) {
	for line := range strings.SplitSeq(output, "\n") {
		insertions, rest, counted := strings.Cut(line, "\t")
		if !counted {
			continue
		}
		deletions, _, _ := strings.Cut(rest, "\t")
		added += numstatCount(insertions)
		deleted += numstatCount(deletions)
	}
	return added, deleted
}

func numstatCount(field string) int {
	n, err := strconv.Atoi(field)
	if err != nil || n < 0 {
		return 0
	}
	return n
}
