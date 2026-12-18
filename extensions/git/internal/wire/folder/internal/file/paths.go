package file

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/repo"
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
	var failure guest.Error
	if errors.As(err, &failure) && failure.Kind == guest.KindNotFound {
		return false, nil
	}
	return false, repo.Denial(err, repo.OpFs)
}
