package hunk

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const (
	minCutRoom      = 2
	cutHeaderFormat = "@@ -%d,%d +%d,%d @@%s\n"
	lineEnding      = "\r\n"
)

func cutHunk(
	hunk []string,
	room int,
) []string {
	if len(hunk) == 0 || room < minCutRoom {
		return nil
	}
	if len(hunk) <= room {
		return hunk
	}
	rest, isHeader := strings.CutPrefix(strings.TrimRight(hunk[0], lineEnding), scan.HunkPrefix)
	shape, parsed := scan.ParseHunkShape(rest)
	if !isHeader || !parsed {
		return nil
	}
	body := hunk[1:room]
	oldCount, newCount, changes := countCut(body)
	if changes == 0 {
		return nil
	}
	_, tail, _ := strings.Cut(rest, scan.HunkEndMarker)
	header := fmt.Sprintf(cutHeaderFormat, shape.OldStart, oldCount, shape.NewStart, newCount, tail)
	return append([]string{header}, body...)
}

func countCut(body []string) (
	oldCount int,
	newCount int,
	changes int,
) {
	for _, line := range body {
		oldLines, newLines, changed := lineWeight(line)
		oldCount += oldLines
		newCount += newLines
		changes += changed
	}
	return oldCount, newCount, changes
}

func lineWeight(line string) (
	oldLines int,
	newLines int,
	changes int,
) {
	if line == "" {
		return 1, 1, 0
	}
	switch line[0] {
	case scan.AddedLine:
		return 0, 1, 1
	case scan.RemovedLine:
		return 1, 0, 1
	case scan.NoNewlineLine:
		return 0, 0, 0
	}
	return 1, 1, 0
}
