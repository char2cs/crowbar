package diff

import (
	"strconv"
	"strings"
)

const (
	hunkEndMarker   = " @@"
	hunkRangeFields = 2
	rangeMinLength  = 2
	implicitLines   = 1
	rangeSeparator  = ","
	addedLine       = '+'
	removedLine     = '-'
)

type HunkShape struct {
	OldStart int `json:"oldStart"`
	OldLines int `json:"oldLines"`
	NewStart int `json:"newStart"`
	NewLines int `json:"newLines"`
}

func parseHunkShape(rest string) (
	shape HunkShape,
	ok bool,
) {
	ranges, _, found := strings.Cut(rest, hunkEndMarker)
	fields := strings.Fields(ranges)
	if !found || len(fields) != hunkRangeFields {
		return HunkShape{}, false
	}
	oldStart, oldLines, oldOK := parseHunkRange(fields[0], removedLine)
	newStart, newLines, newOK := parseHunkRange(fields[1], addedLine)
	if !oldOK || !newOK {
		return HunkShape{}, false
	}
	return HunkShape{OldStart: oldStart, OldLines: oldLines, NewStart: newStart, NewLines: newLines}, true
}

func parseHunkRange(
	field string,
	sign byte,
) (
	start int,
	lines int,
	ok bool,
) {
	if len(field) < rangeMinLength || field[0] != sign {
		return 0, 0, false
	}
	rawStart, rawCount, hasCount := strings.Cut(field[1:], rangeSeparator)
	start, err := strconv.Atoi(rawStart)
	if err != nil {
		return 0, 0, false
	}
	if !hasCount {
		return start, implicitLines, true
	}
	lines, err = strconv.Atoi(rawCount)
	return start, lines, err == nil
}
