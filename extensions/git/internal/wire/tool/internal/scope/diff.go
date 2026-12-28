package scope

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

type Diff interface {
	Window(
		dir string,
		ref string,
		offset int,
		limit int,
	) (
		files []scan.ChangedFile,
		total int,
		err error,
	)
	File(
		dir string,
		ref string,
		path string,
	) (
		file scan.ChangedFile,
		found bool,
		err error,
	)
}
