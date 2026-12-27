package hunk

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const headerFormat = "@@ -%d,%d +%d,%d @@%s\n"

type cursor struct {
	shape scan.HunkShape
	tail  string
}

func enter(line []byte) (
	at cursor,
	entered bool,
) {
	header, isHeader := strings.CutPrefix(string(line), scan.HunkPrefix)
	if !isHeader {
		return cursor{}, false
	}
	shape, parsed := scan.ParseHunkShape(header)
	_, tail, _ := strings.Cut(header, scan.HunkEndMarker)
	return cursor{shape: shape, tail: tail}, parsed
}

func (c cursor) inside() bool {
	return c.shape.OldLines > 0 || c.shape.NewLines > 0
}

func (c cursor) past(line []byte) cursor {
	oldLines, newLines := weight(line)
	c.shape.OldStart, c.shape.OldLines = c.shape.OldStart+oldLines, c.shape.OldLines-oldLines
	c.shape.NewStart, c.shape.NewLines = c.shape.NewStart+newLines, c.shape.NewLines-newLines
	return c
}

func (c cursor) rest() string {
	return header(c.shape, "")
}

func (c cursor) until(end cursor) string {
	shape := c.shape
	shape.OldLines -= end.shape.OldLines
	shape.NewLines -= end.shape.NewLines
	return header(shape, c.tail)
}

func header(
	shape scan.HunkShape,
	tail string,
) string {
	return fmt.Sprintf(headerFormat, shape.OldStart, shape.OldLines, shape.NewStart, shape.NewLines, tail)
}

func weight(line []byte) (
	oldLines int,
	newLines int,
) {
	if len(line) == 0 {
		return 1, 1
	}
	switch line[0] {
	case scan.AddedLine:
		return 0, 1
	case scan.RemovedLine:
		return 1, 0
	case scan.NoNewlineLine:
		return 0, 0
	}
	return 1, 1
}

func changes(line []byte) bool {
	oldLines, newLines := weight(line)
	return oldLines != newLines
}
