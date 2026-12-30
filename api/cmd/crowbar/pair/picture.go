package pair

import (
	"os"
	"strings"

	"github.com/charmbracelet/x/term"
)

const (
	quietModules   = 4
	darkModule     = '1'
	noColorSetting = "NO_COLOR"
	blackOnWhite   = "\x1b[38;5;16;48;5;231m"
	plainAgain     = "\x1b[0m"
)

func inColor(
	rows []string,
) string {
	return halfBlocks(rows, [4]string{" ", "▄", "▀", "█"}, blackOnWhite, plainAgain)
}

func inBlocks(
	rows []string,
) string {
	return halfBlocks(rows, [4]string{"█", "▀", "▄", " "}, "", "")
}

func drawingFor(
	getenv func(string) string,
) func([]string) string {
	if getenv(noColorSetting) != "" {
		return inBlocks
	}
	return inColor
}

func columnsOf(
	out *os.File,
) int {
	width, _, err := term.GetSize(out.Fd())
	if err != nil {
		return 0
	}
	return width
}

func drawingThatFits(
	rows []string,
	columns int,
	draw func([]string) string,
) string {
	fits := len(rows) > 0 && columns >= widthOf(rows)
	if !fits {
		return ""
	}
	return "\n" + draw(rows)
}

func widthOf(
	rows []string,
) int {
	return len(rows) + 2*quietModules
}

func halfBlocks(
	rows []string,
	glyphs [4]string,
	before string,
	after string,
) string {
	var drawn strings.Builder
	side := widthOf(rows)
	for top := 0; top < side; top += 2 {
		drawn.WriteString(before)
		drawn.WriteString(line(rows, glyphs, top-quietModules))
		drawn.WriteString(after + "\n")
	}
	return drawn.String()
}

func line(
	rows []string,
	glyphs [4]string,
	top int,
) string {
	var drawn strings.Builder
	for x := -quietModules; x < len(rows)+quietModules; x++ {
		drawn.WriteString(glyphs[2*darkAt(rows, x, top)+darkAt(rows, x, top+1)])
	}
	return drawn.String()
}

func darkAt(
	rows []string,
	x int,
	y int,
) int {
	inside := y >= 0 && y < len(rows) && x >= 0 && x < len(rows[y])
	if inside && rows[y][x] == darkModule {
		return 1
	}
	return 0
}
