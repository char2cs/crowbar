package scope

import "github.com/char2cs/crowbar/extensions/git/internal/diff"

type Diff interface {
	Files(
		dir string,
		ref string,
	) (
		files []diff.Summary,
		err error,
	)
	Outline(
		dir string,
		ref string,
	) (
		files []diff.FileOutline,
		err error,
	)
}
