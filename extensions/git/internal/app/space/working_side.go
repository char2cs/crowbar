package space

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

type WorkingSide struct {
	Files side.Working
	Git   side.Working
}

func (w WorkingSide) Read(
	dir string,
	path string,
) (
	text string,
	present bool,
	err error,
) {
	text, present, err = w.Files.Read(dir, path)
	if !grantDoesNotReach(err) {
		return text, present, err
	}
	return w.Git.Read(dir, path)
}

func grantDoesNotReach(err error) bool {
	var failure problem.Error
	if !errors.As(err, &failure) {
		return false
	}
	return failure.Kind == problem.KindRefused || failure.Kind == problem.KindNeedsApproval
}
