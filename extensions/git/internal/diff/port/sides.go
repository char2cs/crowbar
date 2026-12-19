package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

type Sides interface {
	Read(
		dir string,
		ref string,
		path string,
		oldPath string,
	) (
		texts side.Texts,
		err error,
	)
}
