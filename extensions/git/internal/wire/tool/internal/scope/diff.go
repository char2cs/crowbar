package scope

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

type Diff interface {
	Files(
		dir string,
		ref string,
	) (
		files []summary.Summary,
		err error,
	)
	Outline(
		dir string,
		ref string,
	) (
		files []scan.FileOutline,
		err error,
	)
}
