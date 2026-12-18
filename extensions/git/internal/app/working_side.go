package app

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

type workingSide struct {
	files side.Working
	git   side.Working
}

func (w workingSide) Read(
	dir string,
	path string,
) (
	text string,
	present bool,
	err error,
) {
	text, present, err = w.files.Read(dir, path)
	if !grantDoesNotReach(err) {
		return text, present, err
	}
	return w.git.Read(dir, path)
}

func grantDoesNotReach(err error) bool {
	var failure problem.Error
	if !errors.As(err, &failure) {
		return false
	}
	return failure.Kind == problem.KindRefused || failure.Kind == problem.KindNeedsApproval
}
