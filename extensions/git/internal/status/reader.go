package status

import (
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status/internal/porcelain"
)

type Reader struct {
	git Git
}

func New(git Git) *Reader {
	return &Reader{git: git}
}

func (r *Reader) Read(
	dir string,
	base string,
) (
	snap porcelain.Snapshot,
	err error,
) {
	out, err := r.git.Run(dir, "status", "--porcelain=v2", "--branch", "--ignored", "-z")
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

const numstatMinFields = 2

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
		fields := strings.Fields(line)
		if len(fields) < numstatMinFields {
			continue
		}
		added += numstatCount(fields[0])
		deleted += numstatCount(fields[1])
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
