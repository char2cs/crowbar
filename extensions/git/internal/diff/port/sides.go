package port

import (
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"
)

type Sides interface {
	Read(
		dir string,
		ref string,
		path string,
		oldPath string,
	) (
		texts source.Texts,
		err error,
	)
}
