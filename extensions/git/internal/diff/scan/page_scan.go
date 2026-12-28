package scan

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/part"
)

const (
	maxFileHunks      = 1000
	maxPageHunks      = 20 * maxFileHunks
	maxPageLines      = 200_000
	uncounted         = -1
	headerBytes       = 64 << 10
	LineFeed          = "\n"
	NoNewlineLine     = '\\'
	contextLine       = ' '
	DiffGitPrefix     = "diff --git "
	renameFromPrefix  = "rename from "
	renameToPrefix    = "rename to "
	copyFromPrefix    = "copy from "
	copyToPrefix      = "copy to "
	newSidePrefix     = "+++ "
	newSideEnd        = "\t"
	binaryPrefix      = "Binary files "
	newFilePrefix     = "new file mode "
	deletedFilePrefix = "deleted file mode "
	oldModePrefix     = "old mode "
	newModePrefix     = "new mode "
	HunkPrefix        = "@@ "
	devNull           = "/dev/null"
)

type PageScan struct {
	lines        *output.Lines
	limit        int
	page         Page
	current      ChangedFile
	parts        part.Cutter
	open         bool
	fileHunks    int
	fileLines    int
	pageHunks    int
	pageLines    int
	oldRemaining int
	newRemaining int
}

func NewPage(limit int) (scan *PageScan) {
	scan = &PageScan{limit: limit, page: Page{Files: []ChangedFile{}}}
	scan.lines = output.NewLines(headerBytes, scan.line)
	return scan
}

func (s *PageScan) Write(data []byte) (
	taken int,
	err error,
) {
	return s.lines.Write(data)
}

func (s *PageScan) Page() Page {
	if s.open {
		s.settle()
	}
	return s.page
}

func (s *PageScan) line(line []byte) error {
	if s.inHunk() {
		return s.body(line)
	}
	if len(line) == 0 {
		return nil
	}
	return s.header(string(line))
}

func (s *PageScan) inHunk() bool {
	return s.oldRemaining > 0 || s.newRemaining > 0
}

func (s *PageScan) body(line []byte) error {
	kind := byte(contextLine)
	if len(line) > 0 {
		kind = line[0]
	}
	switch kind {
	case AddedLine:
		s.newRemaining--
		s.current.Additions++
	case RemovedLine:
		s.oldRemaining--
		s.current.Deletions++
	case NoNewlineLine:
	case contextLine:
		s.oldRemaining--
		s.newRemaining--
	default:
		s.oldRemaining, s.newRemaining = 0, 0
		return s.header(string(line))
	}
	s.fileLines++
	s.parts.Row(kind, len(line))
	return nil
}

func (s *PageScan) header(line string) error {
	if strings.HasPrefix(line, DiffGitPrefix) {
		return s.startFile(line)
	}
	if !s.open {
		return nil
	}
	if strings.HasPrefix(line, HunkPrefix) {
		return s.startHunk(line)
	}
	s.parts.Header()
	s.fileHeader(line)
	return nil
}

func (s *PageScan) fileHeader(line string) {
	switch {
	case strings.HasPrefix(line, renameFromPrefix):
		s.cameFrom(strings.TrimPrefix(line, renameFromPrefix))
	case strings.HasPrefix(line, copyFromPrefix):
		s.cameFrom(strings.TrimPrefix(line, copyFromPrefix))
	case strings.HasPrefix(line, renameToPrefix):
		s.current.Path = unquotePath(strings.TrimPrefix(line, renameToPrefix))
	case strings.HasPrefix(line, copyToPrefix):
		s.current.Path = unquotePath(strings.TrimPrefix(line, copyToPrefix))
	case strings.HasPrefix(line, newSidePrefix):
		s.newSidePath(strings.TrimPrefix(line, newSidePrefix))
	case strings.HasPrefix(line, binaryPrefix):
		s.current.IsBinary = true
		s.current.Additions, s.current.Deletions = uncounted, uncounted
	case strings.HasPrefix(line, newFilePrefix):
		s.current.Status = StatusAdded
	case strings.HasPrefix(line, deletedFilePrefix):
		s.current.Status = StatusDeleted
	case strings.HasPrefix(line, oldModePrefix):
		s.current.OldMode = strings.TrimPrefix(line, oldModePrefix)
	case strings.HasPrefix(line, newModePrefix):
		s.current.NewMode = strings.TrimPrefix(line, newModePrefix)
	}
}

func (s *PageScan) cameFrom(raw string) {
	s.current.OldPath = unquotePath(raw)
	s.current.Status = StatusRenamed
}

func (s *PageScan) newSidePath(raw string) {
	path := strings.TrimSuffix(raw, newSideEnd)
	if path != devNull {
		s.current.Path = trimSideDir(unquotePath(path))
	}
}

func (s *PageScan) startFile(line string) error {
	if s.open {
		s.settle()
	}
	if s.page.Next != nil {
		return output.ErrEnough
	}
	s.current = ChangedFile{
		Path:   diffGitPath(strings.TrimPrefix(line, DiffGitPrefix)),
		Status: StatusModified,
		Hunks:  []HunkShape{},
	}
	s.open = true
	s.fileHunks, s.fileLines = 0, 0
	s.parts = part.Cutter{}
	s.parts.Header()
	return nil
}

func (s *PageScan) startHunk(line string) error {
	if s.full() {
		s.settle()
		return output.ErrEnough
	}
	shape, ok := ParseHunkShape(strings.TrimPrefix(line, HunkPrefix))
	if !ok {
		s.parts.Header()
		return nil
	}
	s.parts.Hunk(shape.OldStart, shape.NewStart)
	s.oldRemaining, s.newRemaining = shape.OldLines, shape.NewLines
	s.fileHunks++
	if s.fileHunks > maxFileHunks {
		s.current.IsPartial = true
		return nil
	}
	s.current.Hunks = append(s.current.Hunks, shape)
	return nil
}

func (s *PageScan) settle() {
	s.open = false
	s.oldRemaining, s.newRemaining = 0, 0
	if s.full() {
		s.page.Next = &Position{Path: s.current.Path}
		return
	}
	s.current.Parts = s.parts.Parts()
	s.page.Files = append(s.page.Files, s.current)
	s.pageHunks += len(s.current.Hunks)
	s.pageLines += s.fileLines
}

func (s *PageScan) full() bool {
	heavy := s.pageHunks >= maxPageHunks || s.pageLines >= maxPageLines
	return heavy || len(s.page.Files) >= s.limit
}
