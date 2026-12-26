package workingside

import (
	"errors"

	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type fallbackSide struct {
	files source.Working
	git   source.Working
}

func NewSide(
	files source.Working,
	git source.Working,
) Side {
	return fallbackSide{files: files, git: git}
}

func (w fallbackSide) Read(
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
