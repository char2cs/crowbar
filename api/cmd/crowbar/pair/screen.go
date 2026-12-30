package pair

import (
	"os"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/term"
)

const (
	scanIt     = "Scan it with your phone"
	makeLarger = "Make this window larger and run crowbar pair again to scan the code."
)

type screen struct {
	columns int
	rows    int
}

func screenOf(
	out *os.File,
) screen {
	columns, rows, err := term.GetSize(out.Fd())
	if err != nil {
		return screen{}
	}
	return screen{columns: columns, rows: rows}
}

func (s screen) drawingThatFits(
	picture []string,
	draw func([]string) string,
	text string,
) string {
	if len(picture) == 0 || s.columns == 0 {
		return ""
	}
	drawn := draw(picture)
	height := s.linesOf("\n"+scanIt) + strings.Count(drawn, "\n") + s.linesOf(text)
	fits := s.columns >= widthOf(picture) && height < s.rows
	if !fits {
		return "\n" + makeLarger + "\n"
	}
	return "\n" + drawn + scanIt + "\n"
}

func (s screen) linesOf(
	text string,
) (
	count int,
) {
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		count += max(1, (utf8.RuneCountInString(line)+s.columns-1)/s.columns)
	}
	return count
}
