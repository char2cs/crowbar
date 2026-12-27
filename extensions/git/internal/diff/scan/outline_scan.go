package scan

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
)

const (
	maxOutlineHunks  = 1000
	headerBytes      = 64 << 10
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

type OutlineScan struct {
	lines        *output.Lines
	outline      Outline
	current      FileOutline
	open         bool
	hunksSeen    int
	oldRemaining int
	newRemaining int
}

func NewOutline() (scan *OutlineScan) {
	scan = &OutlineScan{}
	scan.lines = output.NewLines(headerBytes, scan.line)
	return scan
}

func (s *OutlineScan) Write(data []byte) (
	taken int,
	err error,
) {
	return s.lines.Write(data)
}

func (s *OutlineScan) Outline() Outline {
	s.flush()
	return s.outline
}

func (s *OutlineScan) line(line []byte) error {
	if s.inHunk() {
		s.body(line)
		return nil
	}
	if len(line) > 0 {
		s.header(string(line))
	}
	return nil
}

func (s *OutlineScan) inHunk() bool {
	return s.oldRemaining > 0 || s.newRemaining > 0
}

func (s *OutlineScan) body(line []byte) {
	if len(line) == 0 {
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
		s.header(string(line))
	}
}

func (s *OutlineScan) header(line string) {
	if strings.HasPrefix(line, DiffGitPrefix) {
		s.startFile(line)
		return
	}
	if s.open {
		s.fileHeader(line)
	}
}

func (s *OutlineScan) fileHeader(line string) {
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

func (s *OutlineScan) startFile(line string) {
	s.flush()
	s.current = FileOutline{
		Path:  diffGitPath(strings.TrimPrefix(line, DiffGitPrefix)),
		Hunks: s.current.Hunks[:0],
	}
	s.open = true
	s.hunksSeen = 0
}

func (s *OutlineScan) newSidePath(raw string) {
	if raw != devNull {
		s.current.Path = trimSideDir(unquotePath(raw))
	}
}

func (s *OutlineScan) startHunk(line string) {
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

func (s *OutlineScan) flush() {
	if !s.open {
		return
	}
	s.outline.add(s.current)
	s.open = false
	s.oldRemaining, s.newRemaining = 0, 0
}
