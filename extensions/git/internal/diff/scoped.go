package diff

type scoped struct {
	reader *Reader
	dir    string
	ref    string
	ranged bool
}

func (s scoped) files() (
	files []Summary,
	err error,
) {
	if s.ranged {
		return s.reader.RangeFiles(s.dir, s.ref)
	}
	return s.reader.Files(s.dir, s.ref)
}

func (s scoped) outline() (
	files []FileOutline,
	err error,
) {
	if s.ranged {
		return s.reader.RangeOutline(s.dir, s.ref)
	}
	return s.reader.Outline(s.dir, s.ref)
}
