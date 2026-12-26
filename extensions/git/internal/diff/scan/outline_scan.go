package scan

import "strings"

const (
	maxOutlineHunks  = 1000
	LineFeed         = "\n"
	NoNewlineLine    = '\\'
	contextLine      = ' '
	DiffGitPrefix    = "diff --git "
	renameFromPrefix = "rename from "
	renameToPrefix   = "rename to "
	newSidePrefix    = "+++ "
	binaryPrefix     = "Binary files "
	oldModePrefix    = "old mode "
	newModePrefix    = "new mode "
	HunkPrefix       = "@@ "
	devNull          = "/dev/null"
)

type outlineScan struct {
	files        []FileOutline
	current      FileOutline
	open         bool
	hunksSeen    int
	oldRemaining int
	newRemaining int
}

func Outline(text string) []FileOutline {
	scan := &outlineScan{files: []FileOutline{}}
	for line := range strings.SplitSeq(strings.TrimSuffix(text, LineFeed), LineFeed) {
		scan.line(line)
	}
	scan.flush()
	return scan.files
}

func (s *outlineScan) line(line string) {
	if s.inHunk() {
		s.body(line)
		return
	}
	if line != "" {
		s.header(line)
	}
}

func (s *outlineScan) inHunk() bool {
	return s.oldRemaining > 0 || s.newRemaining > 0
}

func (s *outlineScan) body(line string) {
	if line == "" {
		s.oldRemaining--
		s.newRemaining--
		return
	}
	switch line[0] {
	case AddedLine:
		s.newRemaining--
	case RemovedLine:
		s.oldRemaining--
	case contextLine:
		s.oldRemaining--
		s.newRemaining--
	case NoNewlineLine:
	default:
		s.oldRemaining, s.newRemaining = 0, 0
		s.header(line)
	}
}

func (s *outlineScan) header(line string) {
	if strings.HasPrefix(line, DiffGitPrefix) {
		s.startFile(line)
		return
	}
	if s.open {
		s.fileHeader(line)
	}
}

func (s *outlineScan) fileHeader(line string) {
	switch {
	case strings.HasPrefix(line, HunkPrefix):
		s.startHunk(line)
	case strings.HasPrefix(line, renameFromPrefix):
		s.current.OldPath = unquotePath(strings.TrimPrefix(line, renameFromPrefix))
	case strings.HasPrefix(line, renameToPrefix):
		s.current.Path = unquotePath(strings.TrimPrefix(line, renameToPrefix))
	case strings.HasPrefix(line, newSidePrefix):
		s.newSidePath(strings.TrimPrefix(line, newSidePrefix))
	case strings.HasPrefix(line, binaryPrefix):
		s.current.IsBinary = true
	case strings.HasPrefix(line, oldModePrefix):
		s.current.OldMode = strings.TrimPrefix(line, oldModePrefix)
	case strings.HasPrefix(line, newModePrefix):
		s.current.NewMode = strings.TrimPrefix(line, newModePrefix)
	}
}

func (s *outlineScan) startFile(line string) {
	s.flush()
	s.current = FileOutline{
		Path:  diffGitPath(strings.TrimPrefix(line, DiffGitPrefix)),
		Hunks: []HunkShape{},
	}
	s.open = true
	s.hunksSeen = 0
}

func (s *outlineScan) newSidePath(raw string) {
	if raw != devNull {
		s.current.Path = trimSideDir(unquotePath(raw))
	}
}

func (s *outlineScan) startHunk(line string) {
	shape, ok := ParseHunkShape(strings.TrimPrefix(line, HunkPrefix))
	if !ok {
		return
	}
	s.oldRemaining, s.newRemaining = shape.OldLines, shape.NewLines
	s.hunksSeen++
	if s.hunksSeen > maxOutlineHunks {
		s.current.IsPartial = true
		return
	}
	s.current.Hunks = append(s.current.Hunks, shape)
}

func (s *outlineScan) flush() {
	if !s.open {
		return
	}
	s.current.detach()
	s.files = append(s.files, s.current)
	s.open = false
	s.oldRemaining, s.newRemaining = 0, 0
}
