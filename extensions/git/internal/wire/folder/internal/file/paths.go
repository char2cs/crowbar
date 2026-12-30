package file

import (
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/repo"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

type Paths struct {
	stats Stats
}

func NewPaths(stats Stats) Paths {
	return Paths{stats: stats}
}

func (p Paths) Exists(path string) (
	exists bool,
	err error,
) {
	_, err = p.stats.Stat(path)
	if err == nil {
		return true, nil
	}
	if problem.IsMissing(err) {
		return false, nil
	}
	return false, repo.Denial(err, repo.OpFs)
}
