package port

import (
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"
)

type Files interface {
	Texts(path string) (
		texts source.Texts,
		err error,
	)
}
