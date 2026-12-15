package change

import "github.com/char2cs/crowbar/extensions/git/internal/diff"

type DiffReader interface {
	Files(
		dir string,
		ref string,
	) (
		files []diff.Summary,
		err error,
	)
}
