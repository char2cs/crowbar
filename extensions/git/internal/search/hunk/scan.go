package hunk

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
)

const (
	fileHeader  = "diff --git "
	hunkHeader  = "@@ "
	oldHeader   = "--- "
	newHeader   = "+++ "
	carriage    = "\r"
	addedLine   = '+'
	removedLine = '-'
	contextLine = ' '
)

const (
	MostHits    = 2000
	longestLine = 4 << 20
)

type Scan struct {
	lines     *output.Lines
	match     func(line []byte) bool
	path      string
	oldPath   string
	inHunk    bool
	oldLine   int
	newLine   int
	Hits      []Hit
	Truncated bool
}

func NewScan(match func(line []byte) bool) (scan *Scan) {
	scan = &Scan{match: match}
	scan.lines = output.NewLines(longestLine, scan.line)
	return scan
}

func (s *Scan) Write(data []byte) (
	taken int,
	err error,
) {
	return s.lines.Write(data)
}

func (s *Scan) line(line []byte) error {
	s.consume(bytes.TrimSuffix(line, []byte(carriage)))
	if s.Truncated {
		return output.ErrEnough
	}
	return nil
}

func (s *Scan) consume(line []byte) {
	switch {
	case bytes.HasPrefix(line, []byte(fileHeader)):
		s.startFile()
	case bytes.HasPrefix(line, []byte(hunkHeader)):
		s.startHunk(string(line))
	case s.inHunk:
		s.body(line)
	default:
		s.header(string(line))
	}
}

func (s *Scan) startFile() {
	s.inHunk = false
	s.path = ""
	s.oldPath = ""
}

func (s *Scan) header(line string) {
	if rest, found := strings.CutPrefix(line, oldHeader); found {
		s.oldPath = headerPath(rest)
		return
	}
	rest, found := strings.CutPrefix(line, newHeader)
	if !found {
		return
	}
	s.path = headerPath(rest)
	if s.path == "" {
		s.path = s.oldPath
	}
}

func (s *Scan) startHunk(line string) {
	oldStart, newStart, ok := hunkStarts(line)
	if !ok {
		return
	}
	s.inHunk = true
	s.oldLine = oldStart
	s.newLine = newStart
}

func (s *Scan) body(line []byte) {
	if len(line) == 0 {
		s.oldLine++
		s.newLine++
		return
	}
	switch line[0] {
	case addedLine:
		s.record(line[1:], SideNew, s.newLine)
		s.newLine++
	case removedLine:
		s.record(line[1:], SideOld, s.oldLine)
		s.oldLine++
	case contextLine:
		s.record(line[1:], SideNew, s.newLine)
		s.oldLine++
		s.newLine++
	}
}

func (s *Scan) record(
	content []byte,
	side string,
	number int,
) {
	if !s.match(content) {
		return
	}
	s.Hits = append(s.Hits, Hit{Path: s.path, Side: side, LineNumber: number, Preview: preview(content)})
	s.Truncated = len(s.Hits) >= MostHits
}

const (
	hunkMinFields  = 3
	oldField       = 1
	newField       = 2
	oldSign        = "-"
	newSign        = "+"
	rangeSeparator = ","
)

func hunkStarts(line string) (
	oldStart int,
	newStart int,
	ok bool,
) {
	fields := strings.Fields(line)
	if len(fields) < hunkMinFields {
		return 0, 0, false
	}
	if !strings.HasPrefix(fields[oldField], oldSign) || !strings.HasPrefix(fields[newField], newSign) {
		return 0, 0, false
	}
	oldStart, oldOK := rangeStart(fields[oldField][len(oldSign):])
	newStart, newOK := rangeStart(fields[newField][len(newSign):])
	return oldStart, newStart, oldOK && newOK
}

func rangeStart(field string) (
	start int,
	ok bool,
) {
	raw, _, _ := strings.Cut(field, rangeSeparator)
	start, err := strconv.Atoi(raw)
	if err != nil || start < 0 {
		return 0, false
	}
	return start, true
}

const (
	devNull       = "/dev/null"
	quote         = `"`
	trailerMarker = "\t"
)

func headerPath(field string) string {
	if strings.HasPrefix(field, quote) {
		return unquote(field)
	}
	name, _, _ := strings.Cut(field, trailerMarker)
	if name == devNull {
		return ""
	}
	return name
}

func unquote(quoted string) string {
	unquoted, err := strconv.Unquote(quoted)
	if err != nil {
		return quoted
	}
	return unquoted
}

const previewBytes = 200

func preview(content []byte) string {
	if len(content) <= previewBytes {
		return string(content)
	}
	cut := previewBytes
	for cut > 0 && !utf8.RuneStart(content[cut]) {
		cut--
	}
	return string(content[:cut])
}
