package diff

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

type scoped struct {
	reader *Reader
	Dir    string
	Ref    string
	ranged bool
}

func (s scoped) files() (
	files []summary.Summary,
	err error,
) {
	if s.ranged {
		return s.reader.RangeFiles(s.Dir, s.Ref)
	}
	return s.reader.Files(s.Dir, s.Ref)
}

func (s scoped) outline() (
	files []scan.FileOutline,
	err error,
) {
	if s.ranged {
		return s.reader.RangeOutline(s.Dir, s.Ref)
	}
	return s.reader.Outline(s.Dir, s.Ref)
}
