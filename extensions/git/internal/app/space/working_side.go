package space

import (
	"errors"

	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type WorkingSide struct {
	Files source.Working
	Git   source.Working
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
