package termscreen

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

type squeezedScreen struct {
	rows []string
	text []byte
	from []screenPos
}

func SqueezeScreen(
	output string,
) (
	screen *squeezedScreen,
) {
	screen = &squeezedScreen{rows: strings.Split(output, "\n")}
	for index, row := range screen.rows {
		screen.addRow(index, row)
	}
	return screen
}

func (s *squeezedScreen) addRow(
	index int,
	row string,
) {
	for offset, char := range row {
		if unicode.IsSpace(char) {
			continue
		}
		_, width := utf8.DecodeRuneInString(row[offset:])
		s.addBytes(index, row, offset, width)
	}
}

func (s *squeezedScreen) addBytes(
	index int,
	row string,
	offset int,
	width int,
) {
	s.text = append(s.text, row[offset:offset+width]...)
	for within := range width {
		s.from = append(s.from, screenPos{row: index, offset: offset + within})
	}
}

func (s *squeezedScreen) Find(
	needle string,
) (
	line string,
	found bool,
) {
	squeezed := strings.Join(strings.Fields(needle), "")
	at := bytes.Index(s.text, []byte(squeezed))
	if squeezed == "" || at < 0 {
		return "", false
	}
	first, last := s.from[at], s.from[at+len(squeezed)-1]
	return strings.TrimSpace(s.rows[first.row][:first.offset] + needle + s.rows[last.row][last.offset+1:]), true
}
