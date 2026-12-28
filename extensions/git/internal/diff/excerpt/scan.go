package excerpt

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const (
	rowsBefore  = 3
	mostRows    = 12
	longestLine = 64 << 10
	hunkFormat  = "@@ -%d,%d +%d,%d @@\n"
)

type Scan struct {
	place  Place
	lines  *output.Lines
	head   strings.Builder
	rows   []row
	next   row
	inHunk bool
	begun  bool
	found  bool
}

func New(place Place) (reading *Scan) {
	reading = &Scan{place: place}
	reading.lines = output.NewLines(longestLine, reading.line)
	return reading
}

func (s *Scan) Write(data []byte) (
	taken int,
	err error,
) {
	return s.lines.Write(data)
}

func (s *Scan) Started() bool {
	return s.head.Len() > 0
}

func (s *Scan) Excerpt() Excerpt {
	if !s.found {
		return Excerpt{}
	}
	rows := s.rows
	last := rows[len(rows)-1]
	oldRows, newRows := last.oldLine+last.oldRows-rows[0].oldLine, last.newLine+last.newRows-rows[0].newLine
	var text strings.Builder
	text.WriteString(s.head.String())
	fmt.Fprintf(&text, hunkFormat, rows[0].oldLine, oldRows, rows[0].newLine, newRows)
	for _, shown := range rows {
		text.WriteString(string(shown.text) + scan.LineFeed)
	}
	return Excerpt{Text: text.String()}
}

func (s *Scan) line(line []byte) error {
	if header, isHunk := bytes.CutPrefix(line, []byte(scan.HunkPrefix)); isHunk {
		return s.enter(string(header))
	}
	if !s.inHunk {
		s.head.WriteString(string(line) + scan.LineFeed)
		return nil
	}
	return s.row(line)
}

func (s *Scan) enter(header string) error {
	if s.found {
		return output.ErrEnough
	}
	shape, parsed := scan.ParseHunkShape(header)
	if !parsed {
		return nil
	}
	s.next = row{oldLine: shape.OldStart, newLine: shape.NewStart}
	s.rows, s.inHunk, s.begun = nil, true, false
	return nil
}

func (s *Scan) row(line []byte) error {
	shown := s.next.starting(line)
	if s.found && shown.isPart() {
		return output.ErrEnough
	}
	s.begun = s.begun || shown.isAt(s.place.Side, s.place.Start)
	s.found = s.found || shown.isAt(s.place.Side, s.place.Line)
	s.keep(shown, line)
	s.next = shown.after()
	return nil
}

func (s *Scan) keep(
	shown row,
	line []byte,
) {
	most := mostRows
	if !s.begun {
		most = rowsBefore
	}
	if extra := len(s.rows) + 1 - most; extra > 0 {
		shown.text = s.rows[0].text[:0]
		s.rows = slices.Delete(s.rows, 0, extra)
	}
	shown.text = append(shown.text, line...)
	s.rows = append(s.rows, shown)
}
