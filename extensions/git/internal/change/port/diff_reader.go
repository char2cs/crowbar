package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

type DiffReader interface {
	Files(
		dir string,
		ref string,
	) (
		files []summary.Summary,
		err error,
	)
}
