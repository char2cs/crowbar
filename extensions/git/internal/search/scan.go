package search

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	fileHeader  = "diff --git "
	hunkHeader  = "@@ "
	oldHeader   = "--- "
	newHeader   = "+++ "
	lineBreak   = "\n"
	carriage    = "\r"
	addedLine   = '+'
	removedLine = '-'
	contextLine = ' '
)

type scan struct {
	match     func(string) bool
	limit     int
	path      string
	oldPath   string
	inHunk    bool
	oldLine   int
	newLine   int
	hits      []Hit
	truncated bool
}

func (s *scan) run(output string) {
	for line := range strings.SplitSeq(output, lineBreak) {
		if s.truncated {
			return
		}
		s.consume(strings.TrimSuffix(line, carriage))
	}
}

func (s *scan) consume(line string) {
	switch {
	case strings.HasPrefix(line, fileHeader):
		s.startFile()
	case strings.HasPrefix(line, hunkHeader):
		s.startHunk(line)
	case s.inHunk:
		s.body(line)
	default:
		s.header(line)
	}
}

func (s *scan) startFile() {
	s.inHunk = false
	s.path = ""
	s.oldPath = ""
}

func (s *scan) header(line string) {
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

func (s *scan) startHunk(line string) {
	oldStart, newStart, ok := hunkStarts(line)
	if !ok {
		return
	}
	s.inHunk = true
	s.oldLine = oldStart
	s.newLine = newStart
}

func (s *scan) body(line string) {
	if line == "" {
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

func (s *scan) record(
	content string,
	side string,
	number int,
) {
	if !s.match(content) {
		return
	}
	s.hits = append(s.hits, Hit{Path: s.path, Side: side, LineNumber: number, Preview: preview(content)})
	s.truncated = s.limit > 0 && len(s.hits) >= s.limit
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

func preview(content string) string {
	if len(content) <= previewBytes {
		return content
	}
	cut := previewBytes
	for cut > 0 && !utf8.RuneStart(content[cut]) {
		cut--
	}
	return content[:cut]
}
