package status

import "github.com/char2cs/crowbar/extensions/git/internal/cli"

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
	snap Snapshot,
	err error,
) {
	out, err := r.git.Run(dir, "status", "--porcelain=v2", "--branch", "--ignored", "-z")
	if err != nil {
		return Snapshot{}, err
	}
	if err := cli.RequireSuccess("status", out); err != nil {
		return Snapshot{}, err
	}
	snap = parseStatus(out.Stdout)
	point, err := r.ForkPoint(dir, base)
	if err != nil {
		return Snapshot{}, err
	}
	snap.HasCommits = point.HasCommits
	snap.Added, snap.Deleted, err = r.numstat(dir, point.Commit)
	if err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}
