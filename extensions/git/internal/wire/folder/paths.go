package folder

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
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
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindNotFound {
		return false, nil
	}
	return false, denial(err, opFs)
}
